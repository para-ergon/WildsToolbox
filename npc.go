// SPDX-License-Identifier: GPL-3.0
package main

import "fmt"

// Parameters is a byte array, not a self-describing struct. Do not use the order
// of menu controls as its layout. Copy only a selected actor from a parsed source,
// or match two player-identified styles to exactly one changed parameter.
type npcReference struct {
	label  string
	params map[string][4]byte
}

var cast = []string{"alma", "erik", "gemma"}

func npcActor(field string) int {
	switch field {
	case "alma", "glasses":
		return 0
	case "erik":
		return 1
	case "gemma":
		return 2
	}
	panic("无法识别的同行角色")
}
func (v view) npcParams(s *node, field string) *node {
	n := v.dressPart(s, "NPC")
	if !v.versioned(n, "_NPCData", 20241007004646) {
		return nil
	}
	a := n.get("_NPCData")
	if !a.is(arr) || a.count != 10 {
		return nil
	}
	record := a.at(npcActor(field))
	if !record.classIs("app.savedata.cNPCCustomizeData") {
		return nil
	}
	values := record.get("Parameters")
	if values.is(arr) && values.count == 4 && values.elem == 4 && values.size == 1 {
		return values
	}
	return nil
}
func (v view) npcSnapshot(n *node) (out [4]byte) {
	for i := range out {
		out[i] = byte(v.num(n.at(i).need(4)))
	}
	return
}
func (v view) npcOptions(s *node) objMap {
	out := objMap{}
	for _, key := range cast {
		if n := v.npcParams(s, key); n != nil {
			raw := v.npcSnapshot(n)
			out[key] = objMap{"present": true, "canIdentify": soloCostume(key, raw) >= 0}
		}
	}
	return out
}

// A single save suffices only if the user identifies an actual non-default
// outfit and just one nonzero parameter identifies that exact variant.
// Never use this shortcut for glasses, or with a guessed zero/default.
func soloCostume(key string, params [4]byte) int {
	if key == "glasses" {
		return -1
	}
	found := -1
	for i, x := range params {
		if x == 0 {
			continue
		}
		if _, ok := outfit(key, int(x)); !ok || found != -1 {
			return -1
		}
		found = i
	}
	return found
}
func readReferences(b *bundle) []npcReference {
	var refs []npcReference
	for _, d := range b.docs {
		if d.system {
			continue
		}
		for i := 0; i < 3; i++ {
			t := d.slots().at(i)
			if d.num(t.get("Active")) == 0 {
				continue
			}
			x := npcReference{label: fmt.Sprintf("角色 %d · %s · %s", i+1, d.text(t.get("_BasicData", "CharName")), d.name), params: map[string][4]byte{}}
			for _, key := range cast {
				if n := d.npcParams(t, key); n != nil {
					x.params[key] = d.npcSnapshot(n)
				}
			}
			if len(x.params) > 0 {
				refs = append(refs, x)
			}
		}
	}
	return refs
}
func (s *session) applyNPC(v view, t *node, c request) string {
	actor := cast[npcActor(c.Field)]
	n := v.npcParams(t, actor)
	check(n != nil, "同行角色换装结构不匹配")
	cur := v.npcSnapshot(n)
	p := dressSpec(c.Field)
	var donor [4]byte
	if c.Mode == "copy" || c.Mode == "pair" {
		check(c.Offset >= 0 && c.Offset < len(s.references), "请重新选择参考存档")
		var ok bool
		donor, ok = s.references[c.Offset].params[actor]
		check(ok, "参考角色缺少这套外观")
		if c.Mode == "copy" {
			check(c.Field == actor, "请按人物复制完整造型")
			for i, x := range donor {
				v.put(n.at(i), int64(x))
			}
			return "从参考存档换装 · " + p.title + map[bool]string{true: "与眼镜"}[actor == "alma"]
		}
	}
	check(len(c.IDs) > 0, "请先核对当前穿戴")
	old, ok := outfit(c.Field, c.IDs[0])
	check(ok, "无法识别当前穿戴")
	target, ok := outfit(c.Field, c.Index)
	check(ok, "没有该造型")
	index := -1
	switch c.Mode {
	case "single":
		index = soloCostume(c.Field, cur)
		check(index >= 0 && old.ID > 0 && int(cur[index]) == old.ID, "原造型与存档无法唯一对应。请使用两份游戏存档对照，或复制整套。")
	case "pair":
		check(len(c.IDs) == 2 && c.IDs[0] != c.IDs[1], "请指定两份存档中不同的实际造型")
		alt, ok := outfit(c.Field, c.IDs[1])
		check(ok, "参考款式无效")
		for i, x := range cur {
			if x == donor[i] {
				continue
			}
			check(index < 0 && int(x) == old.ID && int(donor[i]) == alt.ID, "两份存档无法确认唯一对应位置。请确保此人仅变更过这一项。")
			index = i
		}
		check(index >= 0, "两份存档中该人物的穿戴相同")
	default:
		panic("不支持的换装操作")
	}
	v.put(n.at(index).need(4), int64(target.ID))
	return p.title + "　" + old.Name + " → " + target.Name
}
