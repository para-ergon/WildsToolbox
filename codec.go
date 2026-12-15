// SPDX-License-Identifier: GPL-3.0
// Port of kvasszn/ree-save-editor src/save/{mod,game,crypto/{mandarin,util}}.rs.
// Wilds only. No account conversion, no platform override.
package main

import (
	"bytes"
	"compress/flate"
	"crypto/aes"
	"crypto/cipher"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"math/bits"
	"slices"
	"wilds.toolbox/internal/city"
)

var le = binary.LittleEndian

const maxRaw = 128 << 20

func check(ok bool, f string, args ...any) {
	if !ok {
		panic(fmt.Sprintf(f, args...))
	}
}
func sum(b []byte) uint32 {
	h := uint32(0xffffffff)
	n := len(b)
	mix := func(k uint32) uint32 { return bits.RotateLeft32(k*0xcc9e2d51, 15) * 0x1b873593 }
	for len(b) >= 4 {
		h = bits.RotateLeft32(h^mix(le.Uint32(b)), 13)*5 + 0xe6546b64
		b = b[4:]
	}
	var k uint32
	for i, x := range b {
		k |= uint32(x) << (8 * i)
	}
	h ^= mix(k) ^ uint32(n)
	h = (h ^ (h >> 16)) * 0x85ebca6b
	h = (h ^ (h >> 13)) * 0xc2b2ae35
	return h ^ (h >> 16)
}
func hash(s string) uint32 { return sum([]byte(s)) }
func step(x uint64) uint64 {
	z := x + 0x9e3779b97f4a7c15
	z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
	z = (z ^ (z >> 27)) * 0x94d049bb133111eb
	return z ^ (z >> 31)
}
func littleInt(a []byte) *big.Int {
	b := bytes.Clone(a)
	slices.Reverse(b)
	return new(big.Int).SetBytes(b)
}
func unpackHex(s string) *big.Int {
	b, e := hex.DecodeString(s)
	check(e == nil, "常量读取失败")
	return littleInt(b)
}
func putBig(b []byte, n *big.Int) { n.FillBytes(b); slices.Reverse(b) }

type envelope struct {
	header [16]byte
	id     uint64
	rsa    []byte
	tails  [][8]byte
}

func (e *envelope) pc() bool { return e.header[8] == 24 }
func (e *envelope) base() int {
	if e.pc() {
		return 16
	}
	return 12
}
func (e *envelope) mandarin(input []byte, n int, encode bool) []byte {
	check(n > 24 && n <= maxRaw, "PC 数据长度异常")
	s := uint64(0x7a36955255266ced)
	blocks := make([]int, (n+16383)/16384)
	for i := range blocks {
		blocks[i] = int(1+(s&7)) * 16384
		s = step(s)
	}
	s += ^e.id
	var p, r, factor *big.Int
	if encode {
		p = unpackHex("f33b6fb972a0b72515e45c391829e182ad8a9bdc0a64d3444d79c810ab863717")
		r = unpackHex("e66f544afcce68c5ef07b9a07b277585344a1db61376e831f73b9fbd5f44f715")
		r.Exp(r, big.NewInt(20), p)
		factor = new(big.Int).Exp(r, new(big.Int).SetUint64(^e.id), p)
	}
	out := make([]byte, 0, n+131072)
	for i, size := range blocks {
		if n == 0 {
			break
		}
		m := min(n, size)
		n -= m
		var pair [32]byte
		for j := 0; j < 16; j++ {
			s = step(s)
			pair[j] = byte(s)
			pair[16+j] = byte(s >> 8)
		}
		meta := make([]byte, 528)
		buf := make([]byte, size)
		if encode {
			copy(buf, input[:m])
			input = input[m:]
			for j := 0; j < 4; j++ {
				putBig(meta[j*128:j*128+64], r)
				putBig(meta[j*128+64:j*128+128], new(big.Int).Mul(factor, littleInt(pair[j*8:j*8+8])))
			}
			le.PutUint64(meta[512:], city.Hash64(buf[:m]))
			if i < len(e.tails) {
				copy(meta[520:], e.tails[i][:])
			}
		} else {
			check(len(input) >= 528+size, "PC 存档块不完整")
			copy(meta, input[:528])
			copy(buf, input[528:528+size])
			input = input[528+size:]
		}
		for j := range meta {
			s = step(s)
			meta[j] ^= byte(s)
		}
		c, _ := aes.NewCipher(pair[:16])
		cipher.NewOFB(c, pair[16:]).XORKeyStream(buf, buf)
		if encode {
			out = append(out, meta...)
			out = append(out, buf...)
		} else {
			check(le.Uint64(meta[512:]) == city.Hash64(buf[:m]), "PC 数据块 %d 校验失败。请核对这个存档所属的 SteamID64。", i+1)
			e.tails = append(e.tails, [8]byte(meta[520:528]))
			out = append(out, buf[:m]...)
		}
	}
	if encode {
		check(len(e.rsa) == 128, "缺少原存档的账户参数")
		out = append(out, e.rsa...)
	} else {
		check(len(input) == 128, "PC 尾部长度与上游格式不符")
		e.rsa = bytes.Clone(input)
	}
	return out
}
func decode(b []byte, id uint64) (*envelope, []byte) {
	check(len(b) >= 44 && string(b[:4]) == "DSSS", "无法识别存档头。请打开已解密的《荒野》BIN，或 Garlic SaveMgr 的解密 ZIP。")
	check(le.Uint32(b[4:]) == 2, "不支持 DSSS 版本 %d，仅支持版本 2", le.Uint32(b[4:]))
	flags := le.Uint32(b[8:])
	check(flags == 8 || flags == 24, "不支持标志 0x%X，已停止读取", flags)
	check(sum(b[:len(b)-4]) == le.Uint32(b[len(b)-4:]), "存档末尾校验不符。请使用未经其他程序修改的完整备份。")
	e := &envelope{header: [16]byte(b[:16]), id: id}
	v := b[16 : len(b)-4]
	if e.pc() {
		check(id != 0, "PCID")
		check(len(v) > 136, "PC 文件太短")
		v = e.mandarin(v[:len(v)-8], int(le.Uint64(v[len(v)-8:])), false)
	}
	check(len(v) > 24, "压缩头截断")
	n := int(le.Uint32(v[12:]))
	raw := int(le.Uint64(v[16:]))
	check(raw >= 12 && raw <= maxRaw && n > 0 && n <= len(v)-24, "压缩块长度无效或数据超过 128 MiB")
	check(le.Uint64(v) == uint64(n+16) && le.Uint32(v[8:]) == 1, "未知压缩块格式，未执行写入")
	rest := v[24+n:]
	check(len(rest) < 4 && (!e.pc() || len(rest) == 0) && bytes.Equal(rest, make([]byte, len(rest))), "检测到未知附加数据，拒绝丢弃")
	stream := bytes.NewReader(v[24 : 24+n])
	z := flate.NewReader(stream)
	defer z.Close()
	data, err := io.ReadAll(io.LimitReader(z, int64(raw)+1))
	check(err == nil && len(data) == raw && stream.Len() == 0, "Deflate 内容损坏或解压长度不匹配")
	return e, data
}
func (e *envelope) encode(raw []byte) []byte {
	var b bytes.Buffer
	w, _ := flate.NewWriter(&b, 5)
	w.Write(raw)
	w.Close()
	v := make([]byte, 24, 24+b.Len())
	le.PutUint64(v, uint64(b.Len()+16))
	le.PutUint32(v[8:], 1)
	le.PutUint32(v[12:], uint32(b.Len()))
	le.PutUint64(v[16:], uint64(len(raw)))
	v = append(v, b.Bytes()...)
	if e.pc() {
		n := len(v)
		v = le.AppendUint64(e.mandarin(v, n, true), uint64(n))
	}
	out := append(e.header[:], v...)
	for len(out)%4 != 0 {
		out = append(out, 0)
	}
	return le.AppendUint32(out, sum(out))
}
