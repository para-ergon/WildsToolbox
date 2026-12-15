package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"testing"
	"time"
)

func TestPlayer(t *testing.T) {
	file := os.Getenv("WILDS_SAMPLE")
	if file == "" {
		t.Skip("set WILDS_SAMPLE to the path of a private Garlic ZIP")
	}
	a, e := os.ReadFile(file)
	if e != nil {
		t.Fatal(e)
	}
	start := time.Now()
	s := session{bundle: openBundle("PPSA07862_saves_dec.zip", a, 0)}
	st := s.state(request{Doc: -1})
	i, j := st["doc"].(int), st["slot"].(int)
	t.Logf("open + index %v, %d entries, %d saves, %d empty", time.Since(start), st["entries"], len(s.docs), st["free"])
	if !bytes.Equal(s.export(), a) {
		t.Fatal("no-op mismatch")
	}
	d := s.docs[i]
	slot := d.slot(j)
	base := d.inspectBox(slot, false)
	if !bytes.Equal(readDoc(d.name, d.original, 0, 0).output(), d.original) {
		t.Fatal("standalone PS5 copy")
	}
	verifiedBits := 0
	for id, n := range base.nums {
		if n > 0 && d.flag(base.found, id) {
			verifiedBits++
		}
	}
	t.Log("occupied cells", len(base.ids), "with found bit", verifiedBits, "initial title flags verified", len(db.Initial), "title layout", d.titleBits(slot) != nil)
	if verifiedBits != len(base.ids) {
		t.Fatal("item flag validation")
	}
	if len(s.docs) != 2 || d.env.header[8] != 8 || d.version != 20241028234400 {
		t.Fatal("unexpected private fixture")
	}
	v := d.more(slot)
	t.Log("gear", len(v["owned"].([]objMap)), "records", len(v["records"].([]objMap)))
	run := func(r request) { r.Doc = i; r.Slot = j; r.Rev = s.rev; s.run(r) }
	existing, missing := 0, 0
	ids := []int{}
	for _, x := range catalog[0] {
		if x.Monster == "波衣龙" {
			ids = append(ids, x.ID)
			if base.nums[x.ID] > 0 && base.nums[x.ID] != 99 && (existing == 0 || x.ID < existing) {
				existing = x.ID
			}
			if base.ids[x.ID] == nil && (missing == 0 || x.ID < missing) {
				missing = x.ID
			}
		}
	}
	if existing == 0 || missing == 0 {
		t.Skip("a held and a missing Uth Duna material are needed")
	}
	first := base.ids[existing].get("Num")
	logExport := func(tag string) *document {
		start = time.Now()
		b := s.export()
		x := openBundle("roundtrip.zip", b, 0)
		dup := x.docs[i]
		if x.docs[i].env.header != d.env.header || len(x.z.File) != len(s.z.File) {
			t.Fatal("metadata")
		}
		for k, f := range x.z.File {
			if f.Name != s.z.File[k].Name {
				t.Fatal("path")
			}
			if k != dup.entry && !bytes.Equal(readEntry(s.z.File[k], maxInput), readEntry(f, maxInput)) {
				t.Fatal("other zip file")
			}
		}
		t.Log(tag, "export+reopen", time.Since(start), "patches", len(d.edits), "length", len(dup.raw))
		if out := os.Getenv("WILDS_PRIVATE_TEST_OUT"); out != "" {
			if e := os.WriteFile(out+"/"+tag+".bin", dup.original, 0600); e != nil {
				t.Fatal(e)
			}
		}
		return dup
	}
	run(request{Op: "items", Mode: "set", Count: 99, IDs: []int{existing}})
	o := logExport("single")
	want := bytes.Clone(d.raw)
	le.PutUint16(want[first.pos:], 99)
	if !bytes.Equal(want, o.raw) {
		t.Fatal("unrelated field mismatch")
	}
	t.Log("item", existing, base.nums[existing], "to 99, exclusive byte diff OK")
	run(request{Op: "undo"})
	if !bytes.Equal(s.export(), a) {
		t.Fatal("undo")
	}
	run(request{Op: "redo"})
	run(request{Op: "undo"})
	run(request{Op: "items", Mode: "set", Count: 99, IDs: []int{missing}})
	o = logExport("added")
	b := o.inspectBox(o.slot(j), false)
	if !o.flag(b.found, missing) || b.nums[missing] != 99 || len(b.free) != len(base.free)-1 || len(d.edits) > 3 {
		t.Fatal("new item")
	}
	firstFree := base.free[0]
	only := bytes.Clone(d.raw)
	le.PutUint16(only[firstFree.get("ItemIdFixed").pos:], uint16(missing))
	le.PutUint16(only[firstFree.get("Num").pos:], 99)
	word, mask := d.bit(base.found, missing)
	le.PutUint32(only[word.pos:], le.Uint32(only[word.pos:])|uint32(mask))
	if !bytes.Equal(only, o.raw) {
		t.Fatal("new id changed unrelated fields")
	}
	t.Log("new item", missing, "only ID, quantity and found bit; no other changes")
	run(request{Op: "items", Mode: "fill", IDs: ids, Count: 99})
	o = logExport("batch")
	for _, id := range ids {
		l := o.inspectBox(o.slot(j), false)
		if l.nums[id] < 99 || !o.flag(l.found, id) {
			t.Fatal("batch")
		}
	}
	oldname := d.text(slot.get("_BasicData", "CharName"))
	beforeRename := d.render(d.base)
	run(request{Op: "profile", Field: "CharName", Value: "新猎人"})
	renamed := readDoc(d.name, d.output(), 0, 0)
	renamed.putText(renamed.slot(j).get("_BasicData", "CharName"), oldname)
	back := renamed.render(d.base)
	if !bytes.Equal(beforeRename, back) {
		diff := 0
		for k, x := range beforeRename {
			if k >= len(back) {
				break
			}
			if x != back[k] {
				diff++
				if diff <= 8 {
					t.Log("offset", k, x, "→", back[k])
				}
			}
		}
		t.Fatal("string repacking changed other data", diff, len(beforeRename), len(back), slot.get("_BasicData", "CharName").pos, slot.get("_BasicData", "CharName").size)
	}
	run(request{Op: "profile", Field: "CharName", Value: "猎人测试"})
	even := readDoc(d.name, d.output(), 0, 0)
	even.putText(even.slot(j).get("_BasicData", "CharName"), oldname)
	end := int(slot.get("_BasicData", "CharName").pos + slot.get("_BasicData", "CharName").size)
	restored := even.render(d.base)
	if !bytes.Equal(restored[:end], beforeRename[:end]) || !bytes.Equal(restored[align(end, 4):], beforeRename[align(end, 4):]) {
		t.Fatal("unrelated changes outside name and its own padding")
	}
	run(request{Op: "profiles", Values: map[string]string{"Money": "567891", "Point": "3210", "OtomoName": "测试猫", "HunterPoint": "440", "Level": "6"}})
	o = logExport("profile")
	q, _ := o.mandrake(o.slot(j).get("_BasicData", "Money"))
	gp, _ := o.mandrake(o.slot(j).get("_BasicData", "Point"))
	hp, _ := o.mandrake(o.slot(j).get("_BasicData", "HunterPoint"))
	level, _ := o.mandrake(o.slot(j).get("_Otomo", "Level"))
	if hp != 440 || level != 6 {
		t.Fatal("growth fields")
	}
	if q != 567891 || gp != 3210 || o.text(o.slot(j).get("_BasicData", "OtomoName")) != "测试猫" || o.text(o.slot(j).get("_BasicData", "CharName")) != "猎人测试" {
		t.Fatal("profile")
	}
	run(request{Op: "gear", Key: "w:3:13"})
	run(request{Op: "gear", Key: "a:3:2"})
	run(request{Op: "jewels", IDs: []int{0}, Mode: "set", Count: 3})
	run(request{Op: "look", Key: "w:3:1", Count: 1})
	o = logExport("gear")
	if len(o.equipment(o.slot(j)).owned["w:3:13"]) != len(vKeys(v, "w:3:13"))+1 || o.inspectBox(o.slot(j), true).nums[0] != 3 {
		t.Fatal("equipment")
	}
	if len(o.equipment(o.slot(j)).owned["a:3:2"]) != len(vKeys(v, "a:3:2"))+1 || !o.flag(o.lookBits(o.slot(j), "w:3:1"), db.Looks["w:3:1"].Bit) {
		t.Fatal("armor or outer")
	}
	added := o.equipment(o.slot(j)).owned["w:3:13"]
	idx := added[len(added)-1]
	run(request{Op: "swap", Index: idx, Key: "w:3:14"})
	swapped := readDoc(d.name, d.output(), 0, 0)
	swKey, _ := swapped.gearKey(swapped.slot(j).get("_Equip", "_EquipBox").at(idx))
	if swKey != "w:3:14" {
		t.Fatal("template swap")
	}
	run(request{Op: "undo"})
	run(request{Op: "wear", Field: "ot", Index: 0})
	ri := -1
	rv := 0
	for _, x := range v["records"].([]objMap) {
		if x["kill"].(int64) > 0 {
			ri = x["index"].(int)
			rv = int(x["kill"].(int64)) + 1
			run(request{Op: "record", Field: "kill", Index: x["index"].(int), Count: int(x["kill"].(int64)) + 1})
			break
		}
	}
	run(request{Op: "profile", Field: "Charm", Value: strconv.Itoa(-1)})
	run(request{Op: "title", Index: 191, Count: 1})
	o = logExport("records")
	if !o.flag(o.titleBits(o.slot(j)), 191) {
		t.Fatal("new title not set")
	}
	if ri < 0 || o.num(o.slot(j).get("_EnemyReport", "_Boss").at(ri).get("SlayingNum")) != int64(rv) || o.num(o.slot(j).get("_Equip", "_OtEquipIndex", "Index").at(0)) != 0 {
		t.Fatal("record or palico not updated")
	}
	// Additional verified ordinary weapon models. Assert both the gear rows
	// and their individual smithy flags, then roll the whole session back.
	keys := []string{"w:3:9", "w:3:10", "w:3:73", "w:3:74", "w:3:80", "w:3:81", "w:3:85", "w:3:86", "w:3:92", "w:3:93"}
	initialBox := o.equipment(o.slot(j))
	for _, key := range keys {
		run(request{Op: "gear", Key: key})
	}
	o = logExport("tachi")
	outBox := o.equipment(o.slot(j))
	for _, key := range keys {
		model := db.Gear[key]
		if len(outBox.owned[key]) != len(initialBox.owned[key])+1 || !o.flag(o.slot(j).get("_Equip", "_WeaponFlagParam", model.Field), model.Bit) {
			t.Fatal("weapon type or flag", key)
		}
	}
	t.Log("10 additional long swords verified including both Mizutsune models")
	for s.cursor > 0 {
		run(request{Op: "undo"})
	}
	if !bytes.Equal(a, s.export()) {
		t.Fatal("full undo")
	}
	fmt.Println("all private edits reversed")
}
func vKeys(v objMap, key string) []int {
	var list []int
	for _, q := range v["owned"].([]objMap) {
		if q["key"] == key {
			list = append(list, 1)
		}
	}
	return list
}
