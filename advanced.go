// SPDX-License-Identifier: GPL-3.0
package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf16"
)

var typeText = map[int16]string{arr: "数组", obj: "对象", structure: "结构体", str: "文本", 1: "枚举", 2: "布尔", 3: "I8", 4: "U8", 5: "I16", 6: "U16", 7: "I32", 8: "U32", 9: "I64", 10: "U64", 11: "F32", 12: "F64", 13: "字符", 14: "宽字符"}

func label(parent, n *node, i int) string {
	if parent.typ == arr {
		return fmt.Sprintf("[%d]", i)
	}
	if s := names[n.h]; s != "" {
		return s
	}
	if x := classes[n.class]; x != "" {
		return x
	}
	return fmt.Sprintf("#%08X", n.h)
}
func (v view) locate(path []int) (*node, []string, bool) {
	n := &v.root
	trail := []string{}
	blocked := false
	for _, i := range path {
		x := n.at(i)
		check(x != nil, "节点不存在")
		s := label(n, x, i)
		trail = append(trail, s)
		q := strings.ToLower(s)
		if n.typ == obj && n != &v.root && names[x.h] == "" {
			blocked = true
		}
		if strings.HasSuffix(q, "_ver") || strings.Contains(q, "version") || strings.HasPrefix(q, "#") || q == "active" || q == "_maxelement" || q == "userid" || q == "hunterid" || q == "huntershortid" || q == "_boxitem" || q == "_accessorybox" || q == "_title" || q == "_itemfoundflag" || q == "_equipbox" || q == "_itemorder" || q == "_album" || q == "_otequipbox" || q == "_equipindex" || q == "_otequipindex" {
			blocked = true
		}
		if x.classIs("app.savedata.cUserSaveParam") && v.num(x.get("Active")) == 0 {
			blocked = true
		}
		n = x
	}
	return n, trail, blocked
}
func (v view) branch(c request) objMap {
	n, trail, _ := v.locate(c.Path)
	check(c.Offset >= 0 && c.Offset <= int(n.count), "页码无效")
	list := []objMap{}
	filter := strings.ToLower(c.Field)
	num := 0
	for j := 0; j < int(n.count); j++ {
		if filter == "" && j < c.Offset {
			num++
			continue
		}
		x := n.at(j)
		title := label(n, x, j)
		child := x.typ == arr || x.typ == obj
		if filter != "" && !strings.Contains(strings.ToLower(title+" "+classes[x.class]), filter) {
			continue
		}
		num++
		if num <= c.Offset || len(list) >= 120 {
			continue
		}
		_, _, locked := v.locate(append(c.Path, j))
		_, dirty := v.edits[x.pos]
		val := v.show(x)
		if x.typ == str && len(val) > 600 {
			val = string([]rune(val)[:min(200, len([]rune(val)))]) + "…"
			locked = true
		}
		list = append(list, objMap{"title": title, "index": j, "type": typeText[x.typ], "cls": classes[x.class], "child": child, "value": val, "dirty": !child && dirty, "edit": !locked && !child && x.typ != structure})
	}
	return objMap{"trail": trail, "rows": list, "total": num}
}
func (v view) rawEdit(c request) string {
	n, trail, locked := v.locate(c.Path)
	check(!locked && n.typ != arr && n.typ != obj && n.typ != structure, "只读节点")
	prev := v.show(n)
	x := c.Value
	switch n.typ {
	case str:
		check(len(prev) <= 600 && len(utf16.Encode([]rune(x))) <= 128 && !strings.ContainsRune(x, 0), "字符串过长或包含空字符")
		v.putText(n, x)
	case 11, 12:
		f, e := strconv.ParseFloat(x, int(n.size*8))
		check(e == nil && !math.IsInf(f, 0) && !math.IsNaN(f), "请输入有限数值")
		if n.typ == 11 {
			v.set(n, le.AppendUint32(nil, math.Float32bits(float32(f))))
		} else {
			v.set(n, le.AppendUint64(nil, math.Float64bits(f)))
		}
	default:
		if signed(n) {
			q, e := strconv.ParseInt(x, 10, int(n.size*8))
			check(e == nil, "有符号整数超出范围")
			v.put(n, q)
		} else {
			q, e := strconv.ParseUint(x, 10, int(n.size*8))
			check(e == nil && (n.typ != 2 || q <= 1), "无符号整数超出范围，布尔值只允许 0 或 1")
			v.put(n, int64(q))
		}
	}
	return "高级 · " + strings.Join(trail, " / ") + "　" + prev + " → " + v.show(n)
}
func (s *session) state(c request) objMap {
	slots, history := []objMap{}, []objMap{}
	size := 0
	game := ""
	for i, d := range s.docs {
		size += len(d.edits)
		if d.system {
			if n := d.slots().get("_SystemCommon", "GameVersion"); n != nil {
				game = d.show(n)
			}
			slots = append(slots, objMap{"doc": i, "slot": -1, "name": "公共存档", "file": d.name, "ver": d.version})
		} else {
			for j := 0; j < 3; j++ {
				slot := d.slots().at(j)
				if d.num(slot.get("Active")) == 0 {
					continue
				}
				slots = append(slots, objMap{"doc": i, "slot": j, "name": d.text(slot.get("_BasicData", "CharName")), "file": d.name, "ver": d.version})
			}
		}
	}
	check(len(slots) > 0, "未发现已创建的猎人。空白角色槽不能直接激活。")
	for i, h := range s.history {
		history = append(history, objMap{"text": h.label, "detail": h.detail, "done": i < s.cursor})
	}
	if c.Doc < 0 {
		pick := slots[0]
		for _, p := range slots {
			if p["slot"].(int) >= 0 {
				pick = p
				break
			}
		}
		c.Doc = pick["doc"].(int)
		c.Slot = pick["slot"].(int)
	}
	check(c.Doc >= 0 && c.Doc < len(s.docs), "文件选择无效")
	d := s.docs[c.Doc]
	plat := "PS5"
	if d.env.pc() {
		plat = "PC · Steam"
	}
	count := 1
	if s.z != nil {
		count = len(s.z.File)
	}
	info := objMap{"file": s.file, "rev": s.rev, "doc": c.Doc, "slot": c.Slot, "slots": slots, "history": history, "cursor": s.cursor, "platform": plat, "title": s.title, "flags": d.env.header[8], "game": game, "version": d.version, "dataVersion": d.dataVersion, "dirty": size, "entries": count, "zip": s.z != nil}
	if !d.system {
		slot := d.slot(c.Slot)
		b := d.inspectBox(slot, false)
		j := d.inspectBox(slot, true)
		original := view{d.tree, changes{}}
		unseen := 0
		for id, count := range b.nums {
			if _, ok := catalog[0][id]; !ok && count > 0 {
				unseen++
			}
		}
		info["unmapped"] = unseen
		info["nums"] = b.nums
		info["original"] = original.inspectBox(slot, false).nums
		info["free"] = len(b.free)
		info["cap"] = b.size
		info["jewels"] = j.nums
		info["oldJewels"] = original.inspectBox(slot, true).nums
		info["jf"] = len(j.free)
		info["jc"] = j.size
		info["profile"] = d.profile(slot)
		info["time"] = d.num(slot.get("PlayTime"))
		if x := slot.get("_CharacterEdit_Seikret", "Charm"); x.is(1) {
			info["charm"] = d.num(x)
		}
	}
	return info
}
