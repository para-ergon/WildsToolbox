// SPDX-License-Identifier: GPL-3.0
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
)

//go:embed data/*.json
var assets embed.FS

type item struct {
	ID                 int
	Name, Cat, Monster string
	Write, Common      bool
}
type equipment struct {
	Name, Cat, Monster, Info, Field string
	Bit                             int
	Plain                           bool
}
type database struct {
	Gear, Looks         map[string]equipment
	Jewels              []item
	Enemies, Charms, Ot map[int]string
	Amulets             map[string]string
	Titles              map[int]equipment
	Initial             []int
}

var db database
var catalog = [2]map[int]item{{}, {}}
var names = map[uint32]string{}
var classes = map[uint32]string{}

func init() {
	var schema map[string][]string
	var items []item
	for file, dest := range map[string]any{"schema": &schema, "equipment": &db, "items": &items, "wardrobe": &closet} {
		b, err := assets.ReadFile("data/" + file + ".json")
		must(err)
		must(json.Unmarshal(b, dest))
	}
	for k, v := range schema {
		classes[hash(k)] = k
		for _, s := range v {
			names[hash(s)] = s
		}
	}
	for j, list := range [][]item{items, db.Jewels} {
		for _, r := range list {
			catalog[j][r.ID] = r
		}
	}
}

type objMap = map[string]any
type request struct {
	Op, Field, Value, Mode, Key          string
	Rev                                  uint64
	Doc, Slot, Count, Index, Offset, Sex int
	Path, IDs                            []int
	Values                               map[string]string
}
type box struct {
	ids   map[int]*node
	nums  map[int]int
	free  []*node
	size  int
	found *node
}

func (v view) bit(n *node, id int) (*node, int64) {
	check(n.classIs("ace.Bitset") && id >= 0 && int64(id) < v.num(n.get("_MaxElement").need(7)), "标记位超出本存档范围")
	a := n.get("_Value").need(arr)
	return a.at(id / 32).need(8), int64(1) << uint(id%32)
}
func (v view) flag(n *node, id int) bool { x, b := v.bit(n, id); return v.num(x)&b != 0 }
func (v view) setFlag(n *node, id int, on bool) {
	x, b := v.bit(n, id)
	q := v.num(x) &^ b
	if on {
		q |= b
	}
	v.put(x, q)
}
func (v view) inspectBox(s *node, jewel bool) *box {
	list := s.get("_Item", "_BoxItem")
	kind, key, empty := "cItemWork", "ItemIdFixed", 0
	it, nt := int16(6), int16(5)
	if jewel {
		list = s.get("_Equip", "_AccessoryBox")
		kind, key, empty = "cAccessoryWork", "ID", -1
		it, nt = 1, 6
	}
	list.need(arr)
	check(int32(len(list.children)) == list.count && list.count > 0, "未识别库存格式")
	b := &box{ids: map[int]*node{}, nums: map[int]int{}, size: int(list.count), found: s.get("_Item", "_ItemFoundFlag")}
	for j := range list.children {
		r := list.at(j)
		check(r.classIs("app.savedata."+kind) && r.count == 2, "库存第 %d 格格式不符", j+1)
		id := int(v.num(r.get(key).need(it)))
		num := int(v.num(r.get("Num").need(nt)))
		if id == empty && num == 0 {
			b.free = append(b.free, r)
			continue
		}
		check(id != empty && num >= 0 && b.ids[id] == nil, "库存含有重复或异常记录，第 %d 格。为避免误写已停止。", j+1)
		b.ids[id] = r
		b.nums[id] = num
	}
	return b
}
func (v view) stock(s *node, c request) string {
	j, what, key := 0, "道具", "ItemIdFixed"
	maxQty := 9999
	if c.Op == "jewels" {
		j, what, key, maxQty = 1, "装饰品", "ID", 999
		check(v.num(s.get("_Equip", "_AccessoryBox_ver").need(9)) == 20240220093916, "装饰品箱版本不匹配")
	}
	b := v.inspectBox(s, j == 1)
	check(c.Count > 0 && c.Count <= maxQty, "请输入 1 到 %d 之间的整数", maxQty)
	check(len(c.IDs) > 0 && len(c.IDs) <= len(catalog[j]), "请选择要修改的物品")
	check(c.Mode == "set" || c.Mode == "add" || c.Mode == "fill", "批量方式无效")
	count, fresh := 0, 0
	seen := map[int]bool{}
	old := 0
	for _, id := range c.IDs {
		it, ok := catalog[j][id]
		check(ok && it.Write && !seen[id], "所选物品不能放入这个箱子，或存在重复项")
		seen[id] = true
		r := b.ids[id]
		old = b.nums[id]
		num := c.Count
		if c.Mode == "add" {
			num += old
		}
		if c.Mode == "fill" && old >= num {
			continue
		}
		check(num <= maxQty, "%s 修改后超过工具上限 %d，本批未写入", it.Name, maxQty)
		if old == num {
			continue
		}
		if r == nil {
			check(fresh < len(b.free), "剩余 %d 格，整批操作已取消", len(b.free))
			r = b.free[fresh]
			fresh++
			v.put(r.get(key), int64(id))
			if j == 0 {
				v.setFlag(b.found, id, true)
			}
		}
		v.put(r.get("Num"), int64(num))
		count++
	}
	check(count > 0, "数量已满足条件，无需修改")
	if len(c.IDs) == 1 {
		return fmt.Sprintf("%s　%d → %d", catalog[j][c.IDs[0]].Name, old, v.num(func() *node {
			if fresh > 0 {
				return b.free[0].get("Num")
			}
			return b.ids[c.IDs[0]].get("Num")
		}()))
	}
	return fmt.Sprintf("%s · %s %d 种，新增 %d 种（%s %d）", what, "修改", count, fresh, map[string]string{"add": "增加", "set": "设为", "fill": "补至"}[c.Mode], c.Count)
}
func (v view) mandrake(n *node) (int64, int64) {
	b := v.data(n.need(structure))
	check(len(b) == 16, "数值保护结构不匹配")
	x, m := int64(le.Uint64(b)), int64(le.Uint64(b[8:]))
	check(m > 0 && x >= 0 && x%m == 0, "此数值的保护参数无效或尚未初始化")
	return x / m, m
}
func (v view) setMandrake(n *node, x int64) {
	_, m := v.mandrake(n)
	check(x >= 0 && x <= math.MaxInt64/m, "数值超过安全范围")
	b := bytes.Clone(v.data(n))
	le.PutUint64(b, uint64(x*m))
	v.set(n, b)
}

type attr struct {
	key, label, area string
	limit            int64
}

var fields = []attr{
	{"CharName", "猎人名字", "_BasicData", 0}, {"OtomoName", "随从艾露猫", "_BasicData", 0}, {"SeikretName", "鹭鹰龙", "_BasicData", 0}, {"PugeeName", "噗吱猪", "_BasicData", 0},
	{"Money", "金钱", "_BasicData", 99999999}, {"Point", "公会点数", "_BasicData", 9999999}, {"HunterPoint", "猎人点数", "_BasicData", 9999999}, {"Level", "随从等级", "_Otomo", 30},
	{"CurrentExp", "随从当前经验", "_Otomo", -1}, {"TotalMoney", "累计金钱", "_BasicData", -1}, {"TotalPoint", "累计公会点数", "_BasicData", -1},
}

func (v view) profile(s *node) []objMap {
	a := []objMap{}
	for _, f := range fields {
		n := s.get(f.area, f.key)
		if n == nil {
			continue
		}
		var val any
		if f.limit == 0 {
			val = v.text(n)
		} else {
			if !n.is(structure) || n.size != 16 || le.Uint64(v.data(n)[8:]) == 0 {
				continue
			}
			val, _ = v.mandrake(n)
		}
		a = append(a, objMap{"field": f.key, "name": f.label, "value": val, "max": f.limit})
	}
	return a
}
func (v view) changeProfile(s *node, c request) string {
	if c.Field == "Charm" {
		check(v.num(s.get("_CharacterEdit_Seikret_ver").need(9)) == 20240409034207, "鹭鹰龙外观版本不匹配")
		n := s.get("_CharacterEdit_Seikret", "Charm").need(1)
		x, err := strconv.Atoi(c.Value)
		check(err == nil && db.Charms[x] != "", "挂饰无效")
		prev := v.num(n)
		v.put(n, int64(x))
		return fmt.Sprintf("鹭鹰龙挂饰　%s → %s", db.Charms[int(prev)], db.Charms[x])
	}
	for _, f := range fields {
		if f.key == c.Field && f.limit >= 0 {
			check(v.num(s.get(f.area+"_ver").need(9)) == map[string]int64{"_BasicData": 20241002055613, "_Otomo": 20240606032302}[f.area], "属性版本未知")
			n := s.get(f.area, f.key)
			old := ""
			if f.limit == 0 {
				t := strings.TrimSpace(c.Value)
				check(len(utf16.Encode([]rune(t))) <= 16 && t != "" && strings.IndexFunc(t, unicode.IsControl) < 0 && !strings.ContainsAny(t, "<>"), "名字应为 1 到 16 个 UTF-16 单元，不含控制符或尖括号")
				old = v.text(n)
				v.putText(n, t)
				c.Value = t
			} else {
				x, e := strconv.ParseInt(c.Value, 10, 64)
				check(e == nil && x >= 0 && x <= f.limit && (f.key != "Level" || x > 0), "数值超过此项范围")
				current, _ := v.mandrake(n)
				old = fmt.Sprint(current)
				v.setMandrake(n, x)
			}
			return f.label + "　" + old + " → " + c.Value
		}
	}
	panic("不支持此属性")
}

type command struct {
	doc           int
	before, after changes
	label         string
	detail        []string
}
type session struct {
	*bundle
	history    []command
	cursor     int
	rev        uint64
	references []npcReference
}

func (s *session) run(c request) {
	check(c.Rev == s.rev, "界面数据已过期，请刷新后重试")
	switch c.Op {
	case "undo":
		check(s.cursor > 0, "没有可撤销的操作")
		s.cursor--
		h := s.history[s.cursor]
		s.docs[h.doc].edits = h.before
	case "redo":
		check(s.cursor < len(s.history), "没有可恢复的操作")
		h := s.history[s.cursor]
		s.docs[h.doc].edits = h.after
		s.cursor++
	default:
		check(c.Doc >= 0 && c.Doc < len(s.docs), "未选择存档")
		d := s.docs[c.Doc]
		v := view{d.tree, maps.Clone(d.edits)}
		var label string
		var detail []string
		if c.Op == "raw" {
			label = v.rawEdit(c)
		} else {
			slot := d.slot(c.Slot)
			switch c.Op {
			case "items", "jewels":
				before := d.inspectBox(slot, c.Op == "jewels")
				label = v.stock(slot, c)
				after := v.inspectBox(slot, c.Op == "jewels")
				j := 0
				if c.Op == "jewels" {
					j = 1
				}
				for _, id := range c.IDs {
					if before.nums[id] != after.nums[id] {
						detail = append(detail, fmt.Sprintf("%s　%d → %d", catalog[j][id].Name, before.nums[id], after.nums[id]))
					}
				}
			case "profile":
				label = v.changeProfile(slot, c)
			case "profiles":
				check(len(c.Values) > 0, "没有待应用的角色信息")
				for _, f := range fields {
					if val, ok := c.Values[f.key]; ok {
						detail = append(detail, v.changeProfile(slot, request{Field: f.key, Value: val}))
					}
				}
				check(len(detail) == len(c.Values), "存在未知的角色属性")
				label = fmt.Sprintf("角色信息 · 修改 %d 项", len(detail))
				if len(detail) == 1 {
					label = detail[0]
				}
			case "dress":
				label, detail = v.dress(slot, c)
			case "dye":
				label, detail = v.dyeColors(slot, c)
			case "npc":
				label = s.applyNPC(v, slot, c)
			case "record", "look", "gear", "swap", "wear", "title":
				label = v.manage(slot, c)
			default:
				panic("未知操作")
			}
			label = fmt.Sprintf("角色 %d · %s", c.Slot+1, label)
		}
		check(!maps.EqualFunc(v.edits, d.edits, func(a, b patch) bool { return a.size == b.size && bytes.Equal(a.data, b.data) }), "未发生变化")
		h := command{c.Doc, d.edits, v.edits, label, detail}
		s.history = append(s.history[:s.cursor], h)
		s.cursor++
		d.edits = v.edits
		if s.cursor > 150 {
			s.history = slices.Clone(s.history[1:])
			s.cursor--
		}
	}
	s.rev++
}
