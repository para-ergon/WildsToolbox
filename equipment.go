// SPDX-License-Identifier: GPL-3.0
package main

import (
	"fmt"
	"strconv"
	"strings"
)

func (v view) gearKey(n *node) (string, int) {
	n.need(obj)
	cat := int(v.num(n.get("Category_Gender").need(4)))
	a, b := v.num(n.get("FreeVal0").need(7)), v.num(n.get("FreeVal1").need(7))
	switch cat {
	case 0, 1:
		return fmt.Sprintf("a:%d:%d", a, b), cat
	case 13:
		return fmt.Sprintf("w:%d:%d", a, b), cat
	case 21:
		return fmt.Sprintf("t:%d", a), cat
	default:
		return "", cat
	}
}
func (v view) isPlain(n *node) bool {
	if !n.classIs("app.savedata.cEquipWork") || n.count != 12 {
		return false
	}
	for _, k := range []string{"FreeVal2", "BonusByCreating", "BonusByGrinding", "GrindingNum", "FreeVal3", "FreeVal4", "FreeVal5"} {
		if v.num(n.get(k)) != 0 {
			return false
		}
	}
	for _, k := range []string{"BowgunCustomizeId", "EquipmentAccessoryIdArray"} {
		a := n.get(k).need(arr)
		if a.elem != 5 || int(a.count) != map[string]int{"BowgunCustomizeId": 4, "EquipmentAccessoryIdArray": 3}[k] {
			return false
		}
		for i := 0; i < int(a.count); i++ {
			if v.num(a.at(i)) != -1 {
				return false
			}
		}
	}
	return true
}
func group(key string, sex int) string {
	a := strings.Split(key, ":")
	if len(a) != 3 {
		return ""
	}
	if a[0] == "a" {
		return fmt.Sprintf("a:%d:%s", sex, a[2])
	}
	return "w:" + a[1]
}

type stockGear struct {
	templates map[string]*node
	owned     map[string][]int
	empty     *node
	free      int
	worn      map[int]bool
	all       []objMap
}

func (v view) equipment(s *node) *stockGear {
	e := s.get("_Equip")
	a := e.get("_EquipBox").need(arr)
	idx := e.get("_EquipIndex", "Index").need(arr)
	g := &stockGear{templates: map[string]*node{}, owned: map[string][]int{}, worn: map[int]bool{}, all: []objMap{}}
	for i := 0; i < int(idx.count); i++ {
		g.worn[int(v.num(idx.at(i)))] = true
	}
	for i := range a.children {
		n := a.at(i)
		key, cat := v.gearKey(n)
		if cat == 141 {
			if !g.worn[i] {
				if g.empty == nil {
					g.empty = n
				}
				g.free++
			}
			continue
		}
		model := db.Gear[key]
		title, kind := model.Name, model.Cat
		if title == "" {
			title = "未映射装备"
			kind = "其他"
			if cat == 37 {
				title = "猎虫"
				kind = "猎虫"
			} else if cat == 21 {
				title = "未映射护石"
				kind = "护石"
			}
		}
		if cat == 0 || cat == 1 {
			title += []string{" · 男款", " · 女款"}[cat]
		}
		// FreeVal1 is a variant marker, NOT a proven level. Only display a
		// single exact name if the static table offers exactly one variant.
		if cat == 21 && title != "未映射护石" {
			var variants []string
			id := v.num(n.get("FreeVal0"))
			for level := 1; level <= 20; level++ {
				if name := db.Amulets[fmt.Sprintf("%d:%d", id, level)]; name != "" {
					variants = append(variants, name)
				}
			}
			if len(variants) == 1 {
				title = variants[0]
				model.Info = "护石系列"
			}
			if len(variants) > 1 {
				model.Info = "系列 · " + strings.Join(variants, "、")
			}
		}
		g.owned[key] = append(g.owned[key], i)
		plain := model.Plain && v.isPlain(n)
		if plain {
			g.templates[group(key, cat)] = n
		}
		g.all = append(g.all, objMap{"name": title, "cat": kind, "monster": model.Monster, "info": model.Info, "key": key, "index": i, "worn": g.worn[i], "plain": plain && !g.worn[i], "sex": cat})
	}
	return g
}
func (v view) lookBits(s *node, k string) *node {
	x := db.Looks[k]
	e := s.get("_Equip")
	if x.Field == "_OuterArmorFlags" {
		return e.get(x.Field)
	}
	return e.get("_OuterWeaponFlagParam", x.Field)
}
func validBit(v view, n *node, i int) bool {
	return n.classIs("ace.Bitset") && i >= 0 && int64(i) < v.num(n.get("_MaxElement").need(7)) && n.get("_Value").at(i/32).is(8)
}

// *_Fixed is essential here. The 877 and 878 conjunctions differ
// from the ordinal TITLE_ID entries. Fail closed if the initial set differs.
func (v view) titleBits(s *node) *node {
	n := s.get("_HunterProfile", "_Title")
	if !n.classIs("ace.Bitset") || v.num(s.get("_HunterProfile_ver").need(9)) != 20241028234338 || v.num(n.get("_MaxElement").need(7)) != 1600 {
		return nil
	}
	for _, i := range db.Initial {
		if !validBit(v, n, i) || !v.flag(n, i) {
			return nil
		}
	}
	return n
}
func (v view) more(s *node) objMap {
	g := v.equipment(s)
	available := map[string]bool{}
	for k := range g.templates {
		available[k] = true
	}
	looks := map[string]bool{}
	for k, x := range db.Looks {
		n := v.lookBits(s, k)
		if validBit(v, n, x.Bit) {
			looks[k] = v.flag(n, x.Bit)
		}
	}
	records := []objMap{}
	a := s.get("_EnemyReport", "_Boss").need(arr)
	for i := range a.children {
		n := a.at(i)
		x := int(v.num(n.get("FixedId").need(7)))
		name := db.Enemies[x]
		if name == "" || x == 0 {
			continue
		}
		records = append(records, objMap{"name": name, "index": i, "kill": v.num(n.get("SlayingNum")), "capture": v.num(n.get("CaptureNum"))})
	}
	ot := []objMap{}
	idx := s.get("_Equip", "_OtEquipIndex", "Index")
	a = s.get("_Equip", "_OtEquipBox").need(arr)
	for i := range a.children {
		n := a.at(i)
		c := int(v.num(n.get("Category")))
		id := int(v.num(n.get("Series")))
		if c < 0 || c > 2 || id <= 0 {
			continue
		}
		name := db.Ot[id]
		if name == "" {
			name = "未映射系列"
		}
		if c > 0 {
			if x, ok := outfit([]string{"", "itemHELM", "itemBODY"}[c], id); ok {
				name = x.Name
			} else {
				name = "未映射随从防具"
			}
		}
		worn := v.num(idx.at(c).need(7)) == int64(i)
		ot = append(ot, objMap{"index": i, "worn": worn, "cat": []string{"随从武器", "随从头部", "随从身体"}[c], "name": name})
	}
	titles := map[int]bool{}
	if n := v.titleBits(s); n != nil {
		for i := range db.Titles {
			if validBit(v, n, i) {
				titles[i] = v.flag(n, i)
			}
		}
	}
	return objMap{"titles": titles, "owned": g.all, "free": g.free, "templates": available, "looks": looks, "records": records, "ot": ot}
}
func copyTemplate(v view, dst, src *node) {
	check(dst != nil && src != nil && dst.class == src.class && len(dst.children) == len(src.children), "装备模板不匹配")
	for i := range src.children {
		a, b := src.at(i), dst.at(i)
		check(a.typ == b.typ && a.h == b.h && a.size == b.size && a.count == b.count, "模板字段有差异")
		if a.typ == arr {
			check(a.elem == b.elem, "数组类型不同")
			for j := 0; j < int(a.count); j++ {
				v.set(b.at(j), v.data(a.at(j)))
			}
		} else {
			v.set(b, v.data(a))
		}
	}
}
func (v view) manage(s *node, c request) string {
	if c.Op == "title" {
		n := v.titleBits(s)
		x, ok := db.Titles[c.Index]
		check(ok && n != nil && c.Count == 1, "称号映射或初始持有状态不匹配")
		check(!v.flag(n, c.Index), "此称号已解锁")
		v.setFlag(n, c.Index, true)
		return "解锁称号 · " + x.Name
	}
	if c.Op == "record" {
		check(v.num(s.get("_EnemyReport_ver").need(9)) == 20240409034214, "狩猎记录版本不匹配")
		n := s.get("_EnemyReport", "_Boss").at(c.Index)
		check(n.classIs("app.savedata.cBossReportParam") && c.Count >= 0 && c.Count <= 9999, "狩猎记录或数量无效")
		name := db.Enemies[int(v.num(n.get("FixedId").need(7)))]
		check(name != "", "未收录该怪物")
		f := map[string]string{"kill": "SlayingNum", "capture": "CaptureNum"}[c.Field]
		check(f != "", "未知记录")
		x := n.get(f).need(7)
		old := v.num(x)
		check(old > 0, "只开放已产生过的对应记录，避免生成不存在的狩猎或捕获")
		check(c.Count > 0, "记录不能清空")
		v.put(x, int64(c.Count))
		return fmt.Sprintf("%s%s　%d → %d", name, map[string]string{"kill": "讨伐", "capture": "捕获"}[c.Field], old, c.Count)
	}
	check(v.num(s.get("_Equip_ver").need(9)) == 20241028234246, "装备存档版本不匹配")
	if c.Op == "wear" {
		eq := s.get("_Equip")
		if c.Field == "ot" {
			box := eq.get("_OtEquipBox")
			n := box.at(c.Index)
			check(n.classIs("app.savedata.cOtEquipWork"), "没有这件随从装备")
			cat := v.num(n.get("Category").need(1))
			check(cat >= 0 && cat <= 2 && v.num(n.get("Series")) > 0, "随从装备无效")
			loc := eq.get("_OtEquipIndex", "Index").at(int(cat)).need(7)
			prev := box.at(int(v.num(loc)))
			check(prev != nil && v.num(prev.get("Category")) == cat, "当前装备位与目标类别不符")
			v.put(loc, int64(c.Index))
			return fmt.Sprintf("更换随从%s · 第 %d 格", []string{"武器", "头部", "身体"}[cat], c.Index+1)
		}
		box := eq.get("_EquipBox")
		model, cat := v.gearKey(box.at(c.Index))
		check(cat == 21, "只允许直接切换护石")
		idx := eq.get("_EquipIndex", "Index").need(arr)
		var loc *node
		for i := 0; i < int(idx.count); i++ {
			p := idx.at(i).need(7)
			cur := box.at(int(v.num(p)))
			if cur != nil && v.num(cur.get("Category_Gender")) == 21 {
				check(loc == nil, "存在多个护石引用，不能安全切换")
				loc = p
			}
		}
		check(loc != nil, "未找到已佩戴护石的对应位置")
		v.put(loc, int64(c.Index))
		return fmt.Sprintf("更换护石 · %s 第 %d 格", db.Gear[model].Name, c.Index+1)
	}
	if c.Op == "look" {
		x, ok := db.Looks[c.Key]
		check(ok && c.Count == 1, "只能解锁数据库已有的外观")
		n := v.lookBits(s, c.Key)
		check(validBit(v, n, x.Bit), "此存档不包含对应的外观位")
		v.setFlag(n, x.Bit, true)
		return "解锁外观 · " + x.Cat + " " + x.Name + " " + x.Info
	}
	check(c.Op == "gear" || c.Op == "swap", "未知装备操作")
	check(v.num(s.get("_Equip", "_EquipBox_ver").need(9)) == 20241008233708, "装备箱版本不匹配")
	g := v.equipment(s)
	e := s.get("_Equip")
	model := db.Gear[c.Key]
	check(model.Plain && c.Sex >= 0 && c.Sex <= 1, "此型号没有确认过的普通模板")
	groupName := group(c.Key, c.Sex)
	src := g.templates[groupName]
	check(src != nil, "箱内没有可用的同类普通装备模板")
	dst := g.empty
	label := "添加 " + model.Name
	if c.Op == "swap" {
		dst = e.get("_EquipBox").at(c.Index)
		old, sex := v.gearKey(dst)
		check(!g.worn[c.Index] && v.isPlain(dst) && db.Gear[old].Plain && group(old, sex) == groupName, "只支持同类、未穿戴、没有强化或插珠的普通型号")
		label = db.Gear[old].Name + " → " + model.Name
	} else {
		check(dst != nil, "装备箱没有空格")
		copyTemplate(v, dst, src)
	}
	q := strings.Split(c.Key, ":")
	a, _ := strconv.Atoi(q[1])
	b, _ := strconv.Atoi(q[2])
	bits := e.get("_WeaponFlagParam", model.Field)
	if q[0] == "a" {
		bits = e.get([]string{"_ArmorMaleFlagParam", "_ArmorFemaleFlagParam"}[c.Sex], "_ArmorCreatedParam", model.Field)
		check(v.num(dst.get("Category_Gender")) == int64(c.Sex), "防具款式与模板不一致")
	} else {
		check(v.num(dst.get("Category_Gender")) == 13, "种类不一致")
	}
	v.put(dst.get("FreeVal0").need(7), int64(a))
	v.put(dst.get("FreeVal1").need(7), int64(b))
	v.setFlag(bits, model.Bit, true)
	return label
}
