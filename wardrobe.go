// SPDX-License-Identifier: GPL-3.0
package main

import (
	"bytes"
	"fmt"
	"math"

	"strconv"
	"strings"
)

// The keys accepted over HTTP are categories, never field paths, bit numbers or offsets.
type style struct {
	ID         int
	Name       string
	Gate       int
	DLC, Owned bool
}

var closet map[string][]style

type dressColumn struct{ key, title, list string }

var dressColumns = []dressColumn{
	{"ride", "鹭鹰龙骑装", "ride"}, {"pendant", "鹭鹰龙挂饰", "pendant"},
	{"main", "主武器挂饰", "pendant"}, {"sub", "副武器挂饰", "pendant"},
	{"catHead", "随从头部外观", "catHead"}, {"catBody", "随从身体外观", "catBody"}, {"catHand", "随从武器外观", "catHand"},
	{"pFur", "随从花纹", "pFur"}, {"pTail", "随从尾巴", "pTail"}, {"pEar", "随从耳毛", "pEar"}, {"pFace", "随从面部毛发", "pFace"}, {"pLong", "随从长毛", "pLong"},
	{"pPaint1", "随从彩绘一", "pPaint"}, {"pPaint2", "随从彩绘二", "pPaint"},
	{"hair", "猎人发型", "hair"}, {"brow", "猎人眉形", "brow"}, {"beard", "猎人络腮胡", "beard"}, {"moustache", "猎人唇须", "moustache"},
	{"paint1", "猎人彩绘一", "paint"}, {"paint2", "猎人彩绘二", "paint"}, {"paint3", "猎人彩绘三", "paint"},
	{"alma", "阿尔玛服装", "alma"}, {"glasses", "阿尔玛眼镜", "glasses"}, {"erik", "艾瑞克服装", "erik"}, {"gemma", "杰玛服装", "gemma"},
}

func dressSpec(field string) dressColumn {
	for _, p := range dressColumns {
		if p.key == field {
			return p
		}
	}
	panic("未知的外观类别")
}
func outfit(list string, id int) (style, bool) {
	for _, x := range closet[list] {
		if x.ID == id {
			return x, true
		}
	}
	return style{}, false
}
func (v view) versioned(s *node, k string, version int64) bool {
	n := s.get(k + "_ver")
	return n.is(9) && n.size == 8 && v.num(n) == version
}
func (v view) dressPart(s *node, actor string) *node {
	k := "_CharacterEdit_" + actor
	version := map[string]int64{"Seikret": 20240409034207, "Palico": 20240409034057, "Hunter": 20240826053007, "NPC": 20241007004646}[actor]
	if version != 0 && v.versioned(s, k, version) && s.get(k).classIs("app.savedata.cCharacterEdit_"+actor) {
		return s.get(k)
	}
	return nil
}
func (v view) gearPart(s *node) *node {
	if v.versioned(s, "_Equip", 20241028234246) && s.get("_Equip").classIs("app.savedata.cEquipParam") {
		return s.get("_Equip")
	}
	return nil
}
func (v view) dressTarget(s *node, field string) *node {
	var n *node
	switch field {
	case "ride":
		n = v.dressPart(s, "Seikret").get("Equip")
	case "pendant":
		n = v.dressPart(s, "Seikret").get("Charm")
	case "main", "sub":
		e := v.gearPart(s)
		if v.versioned(e, "_CharmEquipped", 20240409034134) && e.get("_CharmEquipped").classIs("app.savedata.cCharmEquipped") {
			n = e.get("_CharmEquipped", map[string]string{"main": "MainCharm", "sub": "SubCharm"}[field])
		}
	case "catHand", "catHead", "catBody":
		e := v.gearPart(s)
		if !v.versioned(e, "_OtOuterArmorCurrent", 20240409034139) {
			return nil
		}
		if field == "catHand" {
			n = e.get("OtOuterWeaponCurrent")
		} else {
			a := e.get("_OtOuterArmorCurrent")
			if a.classIs("app.savedata.cOtOuterArmorSet") && a.get("Armor").is(arr) && a.get("Armor").count == 2 {
				n = a.get("Armor").at(map[string]int{"catHead": 0, "catBody": 1}[field])
			}
		}
	case "pFur", "pTail", "pEar", "pFace", "pLong":
		n = v.dressPart(s, "Palico").get(map[string]string{"pFur": "FurPatternStyle", "pTail": "Tail", "pEar": "EarFur", "pFace": "FacialFur", "pLong": "LongHair"}[field])
	case "hair", "brow", "beard", "moustache":
		n = v.dressPart(s, "Hunter").get(map[string]string{"hair": "HairStyle", "brow": "EyebrowStyle", "beard": "BeardStyle", "moustache": "MoustacheStyle"}[field])
	case "pPaint1", "pPaint2", "paint1", "paint2", "paint3":
		actor, count := "Hunter", int32(3)
		if strings.HasPrefix(field, "pPaint") {
			actor, count = "Palico", 2
		}
		a := v.dressPart(s, actor).get("PaintStyle")
		if a.is(arr) && a.count == count {
			n = a.at(int(field[len(field)-1] - '1'))
		}
	}
	if n.is(1) && n.size == 4 {
		return n
	}
	return nil
}
func (v view) checkedBits(n *node, count int) *node {
	if !n.classIs("ace.Bitset") || !n.get("_MaxElement").is(7) || v.num(n.get("_MaxElement")) != int64(count) {
		return nil
	}
	a := n.get("_Value")
	if !a.is(arr) || int(a.count) != (count+31)/32 || a.elem != 8 || a.size != 4 {
		return nil
	}
	return n
}
func (v view) storyGates(s *node) *node {
	if !v.versioned(s, "_Story", 20241029084840) || !s.get("_Story").classIs("app.savedata.cStoryParam") {
		return nil
	}
	return v.checkedBits(s.get("_Story", "_StoryPackageFlag"), 1000)
}
func (v view) catGates(s *node) *node {
	return v.checkedBits(v.gearPart(s).get("_OtOuterWeaponFlags"), 120)
}

// StoryPackageFlag is derived from missions and dialogues. It can be recomputed by the game.
// Do not edit the underlying progress, the wish-list, DLC mounts or the benefit ledger.
func matchingGates(id int) []string {
	var names []string
	for _, p := range dressColumns {
		if p.key != p.list {
			continue
		}
		for _, x := range closet[p.list] {
			if x.Gate == id && id > 0 {
				names = append(names, p.title+" · "+x.Name)
			}
		}
	}
	return names
}
func (v view) wardrobe(s *node) objMap {
	current := map[string]int{}
	flags := map[int]bool{}
	cats := map[int]bool{}
	story := v.storyGates(s)
	for _, p := range dressColumns {
		if n := v.dressTarget(s, p.key); n != nil {
			id := int(v.num(n))
			if _, ok := outfit(p.list, id); ok {
				current[p.key] = id
			}
		}
		for _, x := range closet[p.list] {
			if x.Gate > 0 && validBit(v, story, x.Gate) {
				flags[x.Gate] = v.flag(story, x.Gate)
			}
		}
	}
	c := v.catGates(s)
	for _, x := range closet["catHand"] {
		if x.ID > 0 && !x.DLC && validBit(v, c, x.ID) {
			cats[x.ID] = v.flag(c, x.ID)
		}
	}
	return objMap{"current": current, "flags": flags, "cats": cats, "colors": v.palette(s), "npc": v.npcOptions(s)}
}
func (v view) dress(s *node, c request) (string, []string) {
	p := dressSpec(c.Field)
	if c.Mode == "wear" {
		x, ok := outfit(p.list, c.Index)
		check(ok, "此款式不在对应的外观库中")
		n := v.dressTarget(s, p.key)
		check(n != nil, "此存档没有可确认的穿戴位置或外观版本不匹配")
		old, ok := outfit(p.list, int(v.num(n)))
		check(ok, "当前款式不在此版本的清单中，已保留原值")
		v.put(n, int64(x.ID))
		return p.title + "　" + old.Name + " → " + x.Name, nil
	}
	check(c.Mode == "unlock" && len(c.IDs) > 0 && len(c.IDs) <= len(closet[p.list]), "解锁列表无效")
	groups := map[int]bool{}
	var detail []string
	for _, id := range c.IDs {
		x, ok := outfit(p.list, id)
		check(ok, "此类外观中没有该款式")
		n, bit := v.storyGates(s), x.Gate
		cat := p.list == "catHand"
		if cat {
			check(id > 0 && !x.DLC, "无法解锁此随从外观")
			n, bit = v.catGates(s), id
		}
		check(bit > 0 && validBit(v, n, bit), "缺少确认过的解锁标记或存档版本不匹配")
		if groups[bit] || v.flag(n, bit) {
			continue
		}
		groups[bit] = true
		v.setFlag(n, bit, true)
		if cat {
			detail = append(detail, p.title+" · "+x.Name)
		} else {
			detail = append(detail, matchingGates(bit)...)
		}
	}
	check(len(detail) > 0, "所选标记已经开启")
	label := fmt.Sprintf("开启外观标记 · %d 组，关联 %d 款", len(groups), len(detail))
	if len(detail) == 1 {
		label = "开启外观标记 · " + detail[0]
	}
	return label, detail
}

// A color is a via.vec4. Channels 0..2 store hue, saturation and brightness.
// Never replace the fourth channel (e.g. pattern alpha) or other components.
type dye struct {
	key, title, actor, part, field string
	version                        int64
}

var dyes = []dye{
	{"sSkin", "肤色", "Seikret", "_BodyColors", "GLayer", 20240409034206},
	{"sUnder", "内侧羽毛", "Seikret", "_BodyColors", "RLayer", 20240409034206},
	{"sOuter", "外侧羽毛", "Seikret", "_BodyColors", "BLayer", 20240409034206},
	{"sPattern", "花纹", "Seikret", "_BodyColors", "ALayer", 20240409034206},
	{"sLeft", "左眼", "Seikret", "_LeftEye", "IrisColor", 20231005080552},
	{"sRight", "右眼", "Seikret", "_RightEye", "IrisColor", 20231005080552},
	{"pOne", "毛色一区", "Palico", "_FurPattern", "RLayer", 20230622011529},
	{"pTwo", "毛色二区", "Palico", "_FurPattern", "GLayer", 20230622011529},
	{"pThree", "毛色三区", "Palico", "_FurPattern", "BLayer", 20230622011529},
	{"pFour", "毛色四区", "Palico", "_FurPattern", "ALayer", 20230622011529},
	{"pLeft", "左眼", "Palico", "_LeftEye", "IrisColor", 20230622011528},
	{"pRight", "右眼", "Palico", "_RightEye", "IrisColor", 20230622011528},
	{"hMain", "主发色", "Hunter", "_Hair", "MainColor", 20230622011521},
	{"hSub", "副发色", "Hunter", "_Hair", "SubColor", 20230622011521},
	{"hLeft", "左眼", "Hunter", "_LeftEye", "IrisColor", 20230622011523},
	{"hRight", "右眼", "Hunter", "_RightEye", "IrisColor", 20230622011523},
}
var dyeMax = [3]float64{360, 100, 100}

func (v view) colorNode(s *node, q dye) (*node, [3]float32) {
	n := v.dressPart(s, q.actor)
	var values [3]float32
	if !v.versioned(n, q.part, q.version) {
		return nil, values
	}
	x := n.get(q.part, q.field)
	if !x.is(structure) || x.size != 16 {
		return nil, values
	}
	b := v.data(x)
	for i, max := range dyeMax {
		val := math.Float32frombits(le.Uint32(b[4*i:]))
		if !(val >= 0 && float64(val) <= max) {
			return nil, values
		}
		values[i] = val
	}
	return x, values
}
func (v view) palette(s *node) []objMap {
	var out []objMap
	for _, q := range dyes {
		if x, values := v.colorNode(s, q); x != nil {
			out = append(out, objMap{"key": q.key, "title": q.title, "actor": q.actor, "values": values})
		}
	}
	return out
}
func (v view) dyeColors(s *node, c request) (string, []string) {
	var detail []string
	for _, q := range dyes {
		val, ok := c.Values[q.key]
		if !ok {
			continue
		}
		n, old := v.colorNode(s, q)
		check(n != nil, "配色版本或原始颜色无效")
		parts := strings.Split(val, ",")
		check(len(parts) == 3, "请输入色相、饱和度与明度")
		b := bytes.Clone(v.data(n))
		var vals [3]float32
		for i, k := range parts {
			f, err := strconv.ParseFloat(k, 64)
			check(err == nil && f >= 0 && f <= dyeMax[i], "配色超出范围")
			vals[i] = float32(f)
			le.PutUint32(b[4*i:], math.Float32bits(vals[i]))
		}
		v.set(n, b)
		owner := map[string]string{"Seikret": "鹭鹰龙", "Palico": "随从", "Hunter": "猎人"}[q.actor]
		detail = append(detail, fmt.Sprintf("%s%s　%v → %v", owner, q.title, old, vals))
	}
	check(len(c.Values) > 0 && len(detail) == len(c.Values), "没有相符的配色区域")
	return fmt.Sprintf("调整配色 · %d 处", len(detail)), detail
}
