// SPDX-License-Identifier: GPL-3.0
package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func refuses(t *testing.T, part string, fn func()) {
	t.Helper()
	defer func() {
		v := recover()
		if v == nil || !strings.Contains(fmt.Sprint(v), part) {
			t.Fatalf("wanted %q, got %v", part, v)
		}
	}()
	fn()
}

// For tests only, make two active slots in upstream's blank fixture. The app has
// no activation or conversion action. Every fixture lives in memory.
func synth(pc bool) []byte {
	e, b := decode(fixture(), 1)
	v := view{parse(b, e.base()), changes{}}
	for j := 0; j < 2; j++ {
		slot := v.root.at(0).get("_Data").at(j)
		v.put(slot.get("Active"), 1)
		v.putText(slot.get("_BasicData", "CharName"), fmt.Sprintf("合成测试%d", j+1))
	}
	if !pc {
		e.header[8] = 8
	}
	return e.encode(v.render(e.base()))
}
func pack(data []byte, names ...string) []byte {
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	must(w.SetComment("QA"))
	for i, name := range names {
		d, e := w.Create(name)
		must(e)
		if i == 0 {
			_, e = d.Write(data)
		} else {
			_, e = d.Write([]byte("opaque file"))
		}
		must(e)
	}
	must(w.Close())
	return buf.Bytes()
}
func TestTwoPlatforms(t *testing.T) {
	for _, pc := range []bool{false, true} {
		t.Run(map[bool]string{true: "Steam", false: "PS5Layout"}[pc], func(t *testing.T) {
			a := synth(pc)
			s := session{bundle: openBundle("data001Slot.bin", a, 1)}
			st := s.state(request{Doc: -1})
			if len(st["slots"].([]objMap)) != 2 || !bytes.Equal(s.export(), a) {
				t.Fatal("no-op or slot count")
			}
			d := s.docs[0]
			s.run(request{Op: "items", Mode: "set", IDs: []int{322}, Count: 99, Slot: 1})
			s.run(request{Op: "profile", Field: "CharName", Value: "小黑猫", Slot: 1, Rev: s.rev})
			out := s.export()
			dup := readDoc("new", out, 1, 0)
			if dup.env.pc() != pc || dup.env.header != d.env.header || !bytes.Equal(dup.env.rsa, d.env.rsa) {
				t.Fatal("wrong metadata")
			}
			if dup.text(dup.slot(1).get("_BasicData", "CharName")) != "小黑猫" || dup.inspectBox(dup.slot(1), false).nums[322] != 99 {
				t.Fatal("changed slot")
			}
			if dup.text(dup.slot(0).get("_BasicData", "CharName")) != "合成测试1" || dup.inspectBox(dup.slot(0), false).nums[322] != 0 {
				t.Fatal("unselected slot changed")
			}
			for s.cursor > 0 {
				s.run(request{Op: "undo", Rev: s.rev})
			}
			if !bytes.Equal(a, s.export()) {
				t.Fatal("undo bytes")
			}
		})
	}
}
func TestValidation(t *testing.T) {
	a := fixture()
	refuses(t, "SteamID64", func() { decode(a, 2) })
	refuses(t, "PCID", func() { decode(a, 0) })
	for _, test := range []struct {
		idx int
		msg string
	}{{0, "存档头"}, {4, "版本"}, {8, "标志"}, {39, "校验不符"}} {
		b := bytes.Clone(a)
		b[test.idx] ^= 1
		refuses(t, test.msg, func() { decode(b, 1) })
	}
	refuses(t, "存档头", func() { decode(a[:22], 1) })
	refuses(t, "未发现已创建", func() { s := session{bundle: openBundle("a", a, 1)}; s.state(request{Doc: -1}) })
	d := readDoc("upstream", a, 1, 0)
	d.put(d.root.at(0).get("_this_ver"), 999)
	refuses(t, "未验证的角色存档版本", func() { d.output() })
	d.edits = changes{}
	d.put(d.slots().at(0).get("_Item", "_BoxItem_ver"), 888)
	refuses(t, "道具箱版本", func() { d.output() })
}
func TestBatchIsAtomic(t *testing.T) {
	a := synth(false)
	s := session{bundle: openBundle("qa", a, 0)}
	d := s.docs[0]
	slot := d.slot(0)
	run := func(mode string, n int, ids ...int) {
		s.run(request{Op: "items", Count: n, Mode: mode, IDs: ids, Rev: s.rev})
	}
	// Simulate one free cell in an isolated test view, without inventing any item IDs.
	rows := slot.get("_Item", "_BoxItem")
	old := *rows
	rows.count = 1
	rows.children = rows.children[:1]
	refuses(t, "剩余", func() { run("set", 99, 322, 323) })
	if len(d.edits) > 0 || s.rev != 0 {
		t.Fatal("partial write")
	}
	run("set", 120, 322)
	refuses(t, "剩余", func() { run("set", 1, 323) })
	refuses(t, "重复", func() { run("set", 130, 322, 322) })
	refuses(t, "上限", func() { run("add", 9999, 322) })
	refuses(t, "请输入", func() { run("set", 0, 322) })
	refuses(t, "不能放入", func() { run("set", 1, -1) })
	refuses(t, "请选择已创建", func() { d.slot(2) })
	if len(s.history) != 1 || d.inspectBox(slot, false).nums[322] != 120 {
		t.Fatal("rollback")
	}
	*rows = old
	run("fill", 99, 322, 323)
	run("add", 5, 323)
	b := d.inspectBox(slot, false)
	if b.nums[322] != 120 || b.nums[323] != 104 || !d.flag(b.found, 323) {
		t.Fatal("fill/add")
	}
	ids := []int{}
	for _, x := range catalog[0] {
		if x.Common {
			ids = append(ids, x.ID)
		}
	}
	slices.Sort(ids)
	if len(ids) != 20 {
		t.Fatal("common items list changed")
	}
	run("fill", 99, ids...)
	dup := readDoc("saved", s.export(), 0, 0)
	l := dup.inspectBox(dup.slot(0), false)
	for _, id := range ids {
		if l.nums[id] != 99 || !dup.flag(l.found, id) {
			t.Fatal("missing common")
		}
	}
	s.run(request{Op: "undo", Rev: s.rev})
	run("set", 42, 323)
	refuses(t, "没有可恢复", func() { s.run(request{Op: "redo", Rev: s.rev}) })
}
func TestArchiveAndSession(t *testing.T) {
	a := synth(false)
	path := "中文/001/data001Slot.bin"
	for _, name := range []string{"../oops", "/oops", "C:/oops", "中文/001/data001slot.BIN"} {
		refuses(t, "ZIP", func() { openBundle("bad.zip", pack(a, path, name), 0) })
	}
	refuses(t, "中央目录", func() { openBundle("bad.zip", []byte("PKbroken"), 0) })
	z := pack(a, path, "中文/001/sce_sys/a.dat")
	s := &server{origin: "http://127.0.0.1:8765", base: "/test/"}
	post := func(api string, data []byte, code int) []byte {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, s.origin+s.base+api, bytes.NewReader(data))
		r.Header.Set("X-Wilds", "1")
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("wanted %d, got %d %s", code, w.Code, w.Body.Bytes()[:min(150, w.Body.Len())])
		}
		return w.Body.Bytes()
	}
	st := post("open?name=a.zip", z, 200)
	var state request
	must(json.Unmarshal(st, &state))
	post("open?name=b.bin", []byte("bad"), 400)
	enc := func(r request) []byte { x, e := json.Marshal(r); must(e); return x }
	if !bytes.Equal(post("export", enc(state), 200), z) {
		t.Fatal("failed open destroyed old file")
	}
	state.Op = "items"
	state.IDs = []int{322}
	state.Count = 99
	state.Mode = "set"
	post("change", enc(state), 200)
	post("change", enc(state), 400)
	post("export", enc(state), 400)
	state.Rev++
	b := post("export", enc(state), 200)
	out := openBundle("a.zip", b, 0)
	if out.z.Comment != "QA" || string(readEntry(out.z.File[1], 64)) != "opaque file" || out.docs[0].inspectBox(out.docs[0].slot(0), false).nums[322] != 99 {
		t.Fatal("ZIP export")
	}
	post("close", enc(state), 200)
	post("export", enc(state), 400)
}

func TestAdvancedAndProfile(t *testing.T) {
	s := session{bundle: openBundle("qa", synth(false), 0)}
	d := s.docs[0]
	idx := func(n *node, name string) int {
		for i := range n.children {
			if n.children[i].h == hash(name) {
				return i
			}
		}
		t.Fatal("missing", name)
		return -1
	}
	root := d.root.at(0)
	p := []int{0, idx(root, "_Data"), 0}
	sel := d.slot(0)
	refuses(t, "只读", func() { s.run(request{Op: "raw", Path: []int{0, idx(root, "_this_ver")}, Value: "99"}) })
	refuses(t, "名字", func() {
		s.run(request{Op: "profiles", Values: map[string]string{"CharName": "名字", "OtomoName": ""}})
	})
	if s.rev != 0 || len(d.edits) != 0 {
		t.Fatal("profile partially committed")
	}
	r := d.branch(request{Path: p, Field: "PlayTime"})
	if r["total"].(int) < 1 {
		t.Fatal("advanced filter")
	}
	play := append(slices.Clone(p), idx(sel, "PlayTime"))
	s.run(request{Op: "raw", Path: play, Value: "123"})
	dup := readDoc("qa", s.export(), 0, 0)
	if dup.num(dup.slot(0).get("PlayTime")) != 123 {
		t.Fatal("raw")
	}
	bad := append(slices.Clone(p), idx(sel, "_Item"), idx(sel.get("_Item"), "_BoxItem"), 0, idx(sel.get("_Item", "_BoxItem").at(0), "Num"))
	refuses(t, "只读", func() { s.run(request{Rev: s.rev, Op: "raw", Path: bad, Value: "22"}) })
	refuses(t, "称号", func() { s.run(request{Rev: s.rev, Op: "title", Index: 191, Count: 1}) })
	refuses(t, "模板", func() { s.run(request{Rev: s.rev, Op: "gear", Key: "w:3:13"}) })
}
func TestManifest(t *testing.T) {
	if len(catalog[0]) != 775 || len(db.Jewels) != 361 || len(db.Titles) != 887 || len(db.Initial) != 172 {
		t.Fatal("resource counts")
	}
	var writable, uth int
	for id, item := range catalog[0] {
		if item.Write {
			writable++
		}
		if item.Monster == "波衣龙" {
			uth++
			if !item.Write || !(id >= 322 && id <= 335 || id == 759) {
				t.Fatal("unexpected Uth Duna resource")
			}
		}
	}
	if writable != 630 || uth != 15 || db.Gear["w:3:16"].Monster != "波衣龙" || db.Titles[191].Name != "期待" {
		t.Fatal("material/weapon/title mappings")
	}
}
