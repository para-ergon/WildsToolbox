// SPDX-License-Identifier: GPL-3.0
package main

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestWardrobeCatalog(t *testing.T) {
	gates := map[int]bool{}
	linked := 0
	for key, n := range map[string]int{"ride": 19, "pendant": 169, "catHead": 71, "catBody": 72, "catHand": 55, "alma": 9, "glasses": 10, "erik": 4, "gemma": 3} {
		if len(closet[key]) != n {
			t.Fatal(key, len(closet[key]))
		}
		ids := map[int]bool{}
		for _, x := range closet[key] {
			if ids[x.ID] || x.Name == "" || x.Gate < 0 || x.Gate >= 1000 {
				t.Fatal(key, x)
			}
			ids[x.ID] = true
			if x.Gate > 0 {
				linked++
				gates[x.Gate] = true
			}
			if key == "pendant" && x.Name != db.Charms[x.ID] {
				t.Fatal("unmatched pendant", x)
			}
		}
	}
	if len(gates) != 36 || linked != 54 || len(matchingGates(425)) != 8 || len(matchingGates(758)) != 2 {
		t.Fatal("reward grouping", linked, len(gates))
	}
	for _, c := range []struct {
		id, flag int
		name     string
	}{{4, 426, "风鸣骑装"}, {5, 425, "古文明骑装"}, {17, 758, "心心念念陆行鸟骑装"}, {8, 0, "清角骑装"}} {
		x, ok := outfit("ride", c.id)
		if !ok || x.Gate != c.flag || x.Name != c.name {
			t.Fatal(c, x)
		}
	}
	t.Log("54 linked styles / 36 story groups, including 3 rides, 34 pendants, 9 costumes and 8 glasses")
}
func TestWardrobeSafety(t *testing.T) {
	a := synth(false)
	s := session{bundle: openBundle("save.bin", a, 0)}
	d := s.docs[0]
	node := d.slot(0)
	status := d.wardrobe(node)
	t.Log("recognized", len(status["current"].(map[string]int)), "wear slots", len(status["flags"].(map[int]bool)), "flags", len(status["colors"].([]objMap)), "colors")
	for _, c := range []request{
		{Op: "dress", Field: "ride", Mode: "wear", Index: 2},
		{Op: "dress", Field: "ride", Mode: "unlock", IDs: []int{4, 8}},
		{Op: "dress", Field: "catBody", Mode: "unlock", IDs: []int{23}},
		{Op: "dress", Field: "catHand", Mode: "unlock", IDs: []int{0}},
		{Op: "dress", Field: "catHand", Mode: "unlock", IDs: []int{76}},
		{Op: "dress", Field: "pendant", Mode: "unlock", IDs: []int{79}},
		{Op: "dress", Field: "_Story", Mode: "unlock", IDs: []int{425}},
		{Op: "dress", Field: "alma", Mode: "wear", Index: 3},
		{Op: "npc", Field: "glasses", Mode: "single", Index: 4, IDs: []int{3}},
		{Op: "dye", Values: map[string]string{"hMain": "NaN,1,2"}},
		{Op: "dye", Values: map[string]string{"sSkin": "30,20,10", "sLeft": "15,33,101"}},
		{Op: "dye", Values: map[string]string{"_BodyColors": "3,4,5"}},
	} {
		refuses(t, "", func() { s.run(c) })
	}
	if s.rev != 0 || s.cursor != 0 || len(d.edits) > 0 || !bytes.Equal(a, s.export()) {
		t.Fatal("failed requests not atomic")
	}
	d.put(node.get("_Story_ver"), 1)
	if d.storyGates(node) != nil {
		t.Fatal("accepted unknown version")
	}
	refuses(t, "", func() { s.run(request{Op: "dress", Mode: "unlock", Field: "ride", IDs: []int{4}}) })
}
func TestNPCControlledTransfer(t *testing.T) {
	b := synth(false)
	s := session{bundle: openBundle("test.bin", b, 0)}
	d := s.docs[0]
	slot := d.slot(0)
	n := d.npcParams(slot, "alma")
	if n == nil {
		t.Fatal("missing npc")
	}
	// Synthetic observations deliberately move the parameter away from index zero.
	for i, x := range []int64{0, 0, 7, 0} {
		d.put(n.at(i), x)
	}
	call := func(c request) { c.Rev = s.rev; s.run(c) }
	refuses(t, "唯一", func() { call(request{Op: "npc", Field: "alma", Mode: "single", Index: 3, IDs: []int{5}}) })
	call(request{Op: "npc", Field: "alma", Mode: "single", Index: 3, IDs: []int{7}})
	if d.npcSnapshot(n) != [4]byte{0, 0, 3, 0} {
		t.Fatal("did not match observed field")
	}
	call(request{Op: "undo"})
	alt := openBundle("alt.bin", b, 0)
	ref := alt.docs[0]
	an := ref.npcParams(ref.slot(0), "alma")
	for i, x := range []int64{0, 0, 3, 0} {
		ref.put(an.at(i), x)
	}
	s.references = readReferences(openBundle("copy.bin", alt.export(), 0))
	call(request{Op: "npc", Field: "alma", Mode: "pair", Index: 2, IDs: []int{7, 3}})
	if d.npcSnapshot(n) != [4]byte{0, 0, 2, 0} {
		t.Fatal("pair match")
	}
	call(request{Op: "undo"})
	s.references[0].params["alma"] = [4]byte{1, 0, 3, 0}
	refuses(t, "唯一", func() { call(request{Op: "npc", Field: "alma", Mode: "pair", Index: 4, IDs: []int{7, 3}}) })
	before := d.npcSnapshot(d.npcParams(slot, "gemma"))
	call(request{Op: "npc", Field: "alma", Mode: "copy"})
	dup := readDoc("other", s.export(), 0, 0)
	if dup.npcSnapshot(dup.npcParams(dup.slot(0), "alma")) != [4]byte{1, 0, 3, 0} || dup.npcSnapshot(dup.npcParams(dup.slot(0), "gemma")) != before {
		t.Fatal("wrong actor")
	}
}
func TestGarlicWardrobe(t *testing.T) {
	file := os.Getenv("WILDS_SAMPLE")
	if file == "" {
		t.Skip("set WILDS_SAMPLE to a private copy of a Garlic ZIP")
	}
	original, err := os.ReadFile(file)
	must(err)
	s := session{bundle: openBundle("verify.zip", original, 0)}
	st := s.state(request{Doc: -1})
	idx, j := st["doc"].(int), st["slot"].(int)
	d := s.docs[idx]
	q := d.slot(j)
	state := d.wardrobe(q)
	current := state["current"].(map[string]int)
	flags := state["flags"].(map[int]bool)
	cats := state["cats"].(map[int]bool)
	t.Log("recognized", len(current), "wear slots", len(flags), "flag groups", len(cats), "ordinary Palico weapon styles", len(d.palette(q)), "color fields")
	if len(flags) != 36 || len(current) != 21 || len(d.palette(q)) != 16 || len(cats) < 45 {
		t.Fatal("layout mismatch", current)
	}
	call := func(c request) { c.Doc = idx; c.Slot = j; c.Rev = s.rev; s.run(c) }
	save := func(tag string) *document {
		out := s.export()
		v := openBundle("verified.zip", out, 0)
		for k, f := range s.z.File {
			other := v.z.File[k]
			if f.Name != other.Name || k != d.entry && !bytes.Equal(readEntry(f, maxInput), readEntry(other, maxInput)) {
				t.Fatal("unrelated ZIP payload")
			}
		}
		dup := v.docs[idx]
		if d.env.header != dup.env.header || dup.version != d.version || d.dataVersion != dup.dataVersion {
			t.Fatal("metadata")
		}
		if folder := os.Getenv("WILDS_PRIVATE_TEST_OUT"); folder != "" {
			must(os.WriteFile(folder+"/"+tag+".bin", dup.original, 0600))
		}
		return dup
	}
	baseline := bytes.Clone(d.raw)
	expected := slices.Clone(baseline)
	mark := func(n *node, i int) {
		word, mask := d.bit(n, i)
		le.PutUint32(expected[word.pos:], le.Uint32(expected[word.pos:])|uint32(mask))
	}
	if !flags[425] {
		call(request{Op: "dress", Field: "ride", Mode: "unlock", IDs: []int{5}})
		mark(q.get("_Story", "_StoryPackageFlag"), 425)
		if len(d.edits) != 1 || len(s.history[0].detail) != 8 || !bytes.Equal(save("oneFlag").raw, expected) {
			t.Fatal("shared flag touched other bytes")
		}
		call(request{Op: "undo"})
		if !bytes.Equal(s.export(), original) {
			t.Fatal("unlock rollback")
		}
		call(request{Op: "redo"})
		t.Log("one shared flag -> eight styles, one-bit diff and byte-exact ZIP undo passed")
	}
	for _, k := range []string{"ride", "pendant", "alma", "glasses", "gemma", "erik", "catHand"} {
		ids := []int{}
		for _, x := range closet[k] {
			if k == "catHand" {
				if ok, found := cats[x.ID]; found && !ok {
					ids = append(ids, x.ID)
					mark(q.get("_Equip", "_OtOuterWeaponFlags"), x.ID)
				}
			} else if x.Gate > 0 && !d.flag(d.storyGates(q), x.Gate) {
				ids = append(ids, x.ID)
				mark(q.get("_Story", "_StoryPackageFlag"), x.Gate)
			}
		}
		if len(ids) > 0 {
			call(request{Op: "dress", Field: k, Mode: "unlock", IDs: ids})
		}
	}
	all := save("wardrobeFlags")
	if !bytes.Equal(expected, all.raw) {
		t.Fatal("unrelated unlock")
	}
	for id := range flags {
		if !all.flag(all.storyGates(all.slot(j)), id) {
			t.Fatal("flag missing", id)
		}
	}
	t.Log("all local gates toggled, unrelated words byte-identical")
	for _, p := range dressColumns {
		id, ok := current[p.key]
		if !ok {
			continue
		}
		for _, x := range closet[p.list] {
			if x.ID != id && !x.DLC && x.ID > 0 {
				n := d.dressTarget(q, p.key)
				call(request{Op: "dress", Field: p.key, Mode: "wear", Index: x.ID})
				le.PutUint32(expected[n.pos:], uint32(x.ID))
				break
			}
		}
	}
	tones := map[string]string{}
	for _, x := range dyes {
		n, _ := d.colorNode(q, x)
		tones[x.key] = "120,50,75"
		for k, b := range []uint32{0x42f00000, 0x42480000, 0x42960000} {
			le.PutUint32(expected[int(n.pos)+4*k:], b)
		}
	}
	call(request{Op: "dye", Values: tones})
	final := save("wardrobe")
	if !bytes.Equal(final.raw, expected) {
		t.Fatal("unrelated style/color/alpha bytes changed")
	}
	t.Log("all 21 appearance slots and 16 colors, other bytes including alpha identical")
	for s.cursor > 0 {
		call(request{Op: "undo"})
	}
	if !bytes.Equal(s.export(), original) {
		t.Fatal("full rollback ZIP")
	}
}
