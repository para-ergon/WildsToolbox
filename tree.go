// SPDX-License-Identifier: GPL-3.0
// Layout from src/save/types.rs. The original decompressed bytes are immutable.
// Retain byte spans for edits and every alignment that can move after a UTF-16 resize.
package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"math"
	"slices"
	"strconv"
	"unicode/utf16"
)

const (
	arr       = -1
	obj       = 17
	str       = 15
	structure = 16
)

type node struct {
	h, class         uint32
	pos, size, count int32
	typ, elem        int16
	children         []node
}

func (n *node) at(i int) *node {
	if n == nil || i < 0 || i >= int(n.count) {
		return nil
	}
	if n.children != nil {
		return &n.children[i]
	}
	return &node{pos: n.pos + int32(i)*n.size, size: n.size, typ: n.elem}
}
func (n *node) get(keys ...string) *node {
	for _, s := range keys {
		if n == nil {
			return nil
		}
		h := hash(s)
		var hit *node
		for j := range n.children {
			if n.children[j].h == h {
				check(hit == nil, "字段重复 %s", s)
				hit = &n.children[j]
			}
		}
		n = hit
	}
	return n
}
func (n *node) is(t int16) bool       { return n != nil && n.typ == t }
func (n *node) classIs(s string) bool { return n.is(obj) && n.class == hash(s) }
func (n *node) need(t int16) *node {
	check(n.is(t), "存档结构与当前版本不一致，缺少字段或字段类型有变化")
	return n
}

type padding struct{ start, end, a int32 }
type tree struct {
	raw  []byte
	base int
	root node
	pads []padding
}
type scanner struct {
	*tree
	off, nodes int
}

func (p *scanner) take(n int) []byte {
	check(n >= 0 && n <= len(p.raw)-p.off, "存档内容在 %X 处截断", p.off)
	p.off += n
	return p.raw[p.off-n : p.off]
}
func (p *scanner) u() uint32 { return le.Uint32(p.take(4)) }
func align(x, a int) int     { return (x + a - 1) &^ (a - 1) }
func (p *scanner) pad(a int) {
	x := p.off
	skip := align(x+p.base, a) - p.base - x
	p.take(skip)
	if a > 4 {
		p.pads = append(p.pads, padding{int32(x), int32(p.off), int32(a)})
	}
}
func (p *scanner) alloc(n int) []node {
	p.nodes += n
	check(n >= 0 && p.nodes <= 3600000 && n <= len(p.raw)-p.off, "对象数量异常，无法安全解析")
	return make([]node, n)
}

var widths = []int{0, 0, 1, 1, 1, 2, 2, 4, 4, 8, 8, 4, 8, 1, 2}

func sizeOK(t int32, s int) bool {
	if t == structure {
		return s > 0 && s <= 65536
	}
	if t == 1 {
		return s == 1 || s == 2 || s == 4 || s == 8
	}
	return t >= 2 && t <= 14 && widths[t] == s
}
func (p *scanner) value(n *node, t int32, sz, depth int) {
	check(depth < 96, "存档层级过深")
	n.typ = int16(t)
	n.pos = int32(p.off)
	switch t {
	case obj:
		cnt := int(p.u())
		n.class = p.u()
		check(cnt <= 65535 && cnt <= (len(p.raw)-p.off)/8, "对象字段数异常")
		n.count = int32(cnt)
		n.children = p.alloc(cnt)
		for j := range n.children {
			f := &n.children[j]
			f.h = p.u()
			kind := int32(p.u())
			p.value(f, kind, -1, depth+1)
			p.pad(4)
		}
	case arr:
		p.pad(4)
		elem := int32(p.u())
		s := int(p.u())
		l := int(p.u())
		mode := p.u()
		check(mode <= 1 && l <= maxRaw && elem >= -1 && elem <= 17, "数组参数异常")
		n.elem = int16(elem)
		n.count = int32(l)
		if mode == 1 && p.off+4 <= len(p.raw) && le.Uint32(p.raw[p.off:]) == 0xffeeffee {
			p.take(4 + 4*l)
		}
		if mode == 0 && elem != str && elem != arr && sizeOK(elem, s) && s <= 8 && elem != structure {
			if l != 0 {
				p.pad(s)
			}
			n.pos = int32(p.off)
			n.size = int32(s)
			p.take(l * s)
		} else {
			check(l == 0 || mode == 1 || elem == str || elem == arr || sizeOK(elem, s), "无法识别数组元素")
			n.children = p.alloc(l)
			for j := range n.children {
				if mode == 1 {
					p.value(&n.children[j], obj, -1, depth+1)
				} else {
					p.value(&n.children[j], elem, s, depth+1)
				}
			}
		}
		p.pad(4)
	case str:
		p.pad(4)
		n.pos = int32(p.off)
		l := int(p.u())
		p.take(l * 2)
		n.size = int32(l*2 + 4)
	default:
		if sz < 0 {
			p.pad(4)
			sz = int(p.u())
		}
		check(sizeOK(t, sz), "未支持的字段类型 %d / %d，位置 %X", t, sz, p.off)
		p.pad(sz)
		n.pos = int32(p.off)
		n.size = int32(sz)
		p.take(sz)
	}
}
func parse(raw []byte, base int) *tree {
	t := &tree{raw: raw, base: base}
	p := scanner{tree: t}
	t.root.typ = obj
	for len(raw)-p.off >= 12 {
		n := node{h: p.u()}
		p.value(&n, obj, -1, 0)
		t.root.children = append(t.root.children, n)
	}
	t.root.count = int32(len(t.root.children))
	check(t.root.count > 0 && len(raw)-p.off < 8, "根对象或尾部结构不匹配")
	return t
}

type patch struct {
	size int32
	data []byte
}
type changes map[int32]patch
type view struct {
	*tree
	edits changes
}

func (v view) data(n *node) []byte {
	check(n != nil && n.typ != arr && n.typ != obj, "未识别的数据项")
	if b, ok := v.edits[n.pos]; ok {
		return b.data
	}
	return v.raw[n.pos : n.pos+n.size]
}
func signed(n *node) bool { return n.typ == 1 || n.typ == 3 || n.typ == 5 || n.typ == 7 || n.typ == 9 }
func (v view) num(n *node) int64 {
	b := v.data(n)
	var u uint64
	switch len(b) {
	case 1:
		u = uint64(b[0])
	case 2:
		u = uint64(le.Uint16(b))
	case 4:
		u = uint64(le.Uint32(b))
	case 8:
		u = le.Uint64(b)
	default:
		panic("不支持的数字宽度")
	}
	if signed(n) {
		shift := 64 - len(b)*8
		return int64(u<<shift) >> shift
	}
	return int64(u)
}
func (v view) text(n *node) string {
	b := v.data(n.need(str))[4:]
	a := make([]uint16, len(b)/2)
	for i := range a {
		a[i] = le.Uint16(b[2*i:])
	}
	return string(utf16.Decode(a))
}
func (v view) show(n *node) string {
	switch n.typ {
	case obj, arr:
		return fmt.Sprint(n.count)
	case str:
		return v.text(n)
	case 11:
		return strconv.FormatFloat(float64(math.Float32frombits(le.Uint32(v.data(n)))), 'g', -1, 32)
	case 12:
		return strconv.FormatFloat(math.Float64frombits(le.Uint64(v.data(n))), 'g', -1, 64)
	case structure:
		b := v.data(n)
		return hex.EncodeToString(b[:min(len(b), 64)])
	case 10:
		return strconv.FormatUint(uint64(v.num(n)), 10)
	default:
		return strconv.FormatInt(v.num(n), 10)
	}
}
func (v view) set(n *node, b []byte) {
	check(n != nil && n.typ != obj && n.typ != arr && (n.typ == str || len(b) == int(n.size)), "禁止改变字段宽度")
	if bytes.Equal(v.raw[n.pos:n.pos+n.size], b) {
		delete(v.edits, n.pos)
	} else {
		v.edits[n.pos] = patch{n.size, b}
	}
}
func (v view) put(n *node, x int64) {
	var a [8]byte
	le.PutUint64(a[:], uint64(x))
	check(n != nil && n.size <= 8, "数字类型不匹配")
	v.set(n, a[:n.size])
	check(v.num(n) == x, "数字超出存储范围")
}
func (v view) putText(n *node, s string) {
	a := utf16.Encode([]rune(s))
	b := le.AppendUint32(nil, uint32(len(a)))
	for _, u := range a {
		b = le.AppendUint16(b, u)
	}
	v.set(n.need(str), b)
}

// Re-emit byte spans verbatim except explicit replacements and alignment gaps.
// The base is immutable in production. Tests also use 12 to synthesize the PS5 layout.
func (v view) render(base int) []byte {
	keys := make([]int, 0, len(v.edits))
	resize := base != v.base
	for k, p := range v.edits {
		keys = append(keys, int(k))
		if len(p.data) != int(p.size) {
			resize = true
		}
	}
	if !resize {
		b := bytes.Clone(v.raw)
		for k, p := range v.edits {
			copy(b[k:], p.data)
		}
		return b
	}
	slices.Sort(keys)
	out := make([]byte, 0, len(v.raw)+256)
	last := 0
	emit := func(end int) {
		check(end >= last, "字段写入重叠")
		out = append(out, v.raw[last:end]...)
		last = end
	}
	replace := func(k int) {
		emit(k)
		p := v.edits[int32(k)]
		out = append(out, p.data...)
		last += int(p.size)
		if len(p.data) == int(p.size) {
			return
		}
		// The bytes after UTF-16 can contain old memory. Reuse a matching gap.
		// When the resized name takes its place there is no gap to carry forward.
		edge := align(last, 4)
		need := align(len(out), 4) - len(out)
		if need == edge-last {
			out = append(out, v.raw[last:edge]...)
		} else {
			out = append(out, make([]byte, need)...)
		}
		last = edge
	}
	for _, a := range v.pads {
		for len(keys) > 0 && keys[0] < int(a.start) {
			replace(keys[0])
			keys = keys[1:]
		}
		emit(int(a.start))
		need := align(len(out)+base, int(a.a)) - len(out) - base
		old := v.raw[a.start:a.end]
		if need == len(old) {
			out = append(out, old...)
		} else {
			for _, b := range old {
				check(b == 0, "发现非零对齐数据，无法安全调整字符串长度")
			}
			out = append(out, make([]byte, need)...)
		}
		last = int(a.end)
	}
	for _, k := range keys {
		replace(k)
	}
	emit(len(v.raw))
	return out
}

// A successful parse alone does not guarantee that a resized string kept later
// fields aligned. Compare every re-read value with the intended view, including
// unrecognized hashes. Primitive arrays use a fast path when they did not change.
func (v view) verify(dup view) {
	var walk func(x, y *node)
	walk = func(x, y *node) {
		check(x.h == y.h && x.class == y.class && x.count == y.count && x.typ == y.typ && x.elem == y.elem && len(x.children) == len(y.children), "复读后对象结构发生变化，已停止导出")
		if x.typ != obj && x.typ != arr {
			check(bytes.Equal(v.data(x), dup.data(y)), "复读后字段值有差异，已停止导出")
			return
		}
		if x.typ == arr && x.children == nil && x.count > 0 {
			check(x.size == y.size, "复读后数组宽度有变化")
			if bytes.Equal(v.raw[x.pos:x.pos+x.size*x.count], dup.raw[y.pos:y.pos+y.size*y.count]) {
				// There cannot be a changed primitive here if it matches the original.
				// Skip only if no intended patch intersects the original array.
				changed := false
				if x.count < 128 {
					for j := int32(0); j < x.count; j++ {
						if _, ok := v.edits[x.pos+j*x.size]; ok {
							changed = true
							break
						}
					}
				} else {
					for k := range v.edits {
						if k >= x.pos && k < x.pos+x.size*x.count {
							changed = true
							break
						}
					}
				}
				if !changed {
					return
				}
			}
			for j := 0; j < int(x.count); j++ {
				walk(x.at(j), y.at(j))
			}
			return
		}
		for j := range x.children {
			walk(&x.children[j], &y.children[j])
		}
	}
	walk(&v.root, &dup.root)
}
