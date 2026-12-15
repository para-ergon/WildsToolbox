// SPDX-License-Identifier: GPL-3.0
package main

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"path"
	"strings"
)

const maxInput = 256 << 20

type document struct {
	view
	original             []byte
	env                  *envelope
	name                 string
	entry                int
	system               bool
	version, dataVersion int64
}

func (d *document) slots() *node { return d.root.at(0).get("_Data") }
func (d *document) slot(i int) *node {
	n := d.slots().at(i)
	check(!d.system && n.classIs("app.savedata.cUserSaveParam") && d.num(n.get("Active").need(4)) != 0, "请选择已创建的角色")
	return n
}
func readDoc(name string, b []byte, id uint64, entry int) *document {
	e, raw := decode(b, id)
	v := view{parse(raw, e.base()), changes{}}
	d := &document{view: v, env: e, original: b, name: name, entry: entry}
	r := d.root.at(0)
	check(d.root.count == 2 && r.h == 0xdbe3f199 && d.root.at(1).h == 0x85e904c1 && d.root.at(1).classIs("via.storage.saveService.SaveFileDetail"), "存档主体或文件详情结构未知，原件未修改")
	d.system = r.classIs("app.savedata.cSystemSaveData")
	check(d.system || r.classIs("app.savedata.cUserSaveData"), "这不是已支持的《荒野》角色或公共存档")
	d.version = d.num(r.get("_this_ver").need(9))
	d.dataVersion = d.num(r.get("_Data_ver").need(9))
	if d.system {
		check(d.version == 20241008233651 && d.dataVersion == 20241008233650 && d.slots().classIs("app.savedata.cSystemSaveParam"), "未验证的公共存档版本 %d / %d", d.version, d.dataVersion)
		game := d.slots().get("_SystemCommon", "GameVersion")
		check(game != nil && d.num(game) == 9, "尚未验证该公共存档的游戏内部版本，目前支持 9")
	} else {
		check(d.version == 20241028234400 && d.dataVersion == 20241028234356, "未验证的角色存档版本 %d / %d，已拒绝写入", d.version, d.dataVersion)
		slots := d.slots().need(arr)
		check(slots.count == 3 && len(slots.children) == 3, "角色槽布局不匹配")
		for i := range slots.children {
			slot := slots.at(i)
			check(slot.classIs("app.savedata.cUserSaveParam") && slot.get("_Item").classIs("app.savedata.cItemParam") && slot.get("_BasicData").classIs("app.savedata.cBasicParam"), "角色槽结构不匹配")
			check(d.num(slot.get("_Item_ver").need(9)) == 20240826032042 && d.num(slot.get("_Item", "_BoxItem_ver").need(9)) == 20240605000450, "该存档的道具箱版本尚未验证")
			d.num(slot.get("Active").need(4))
			d.text(slot.get("_BasicData", "CharName"))
			box := slot.get("_Item", "_BoxItem").need(arr)
			check(box.count == 900 && len(box.children) == 900, "道具箱容量不匹配")
		}
	}
	return d
}
func (d *document) output() []byte {
	raw := d.render(d.base)
	b := d.original
	if len(d.edits) != 0 {
		b = d.env.encode(raw)
	}
	check(len(b) <= maxInput, "生成文件过大")
	// Refuse to export even a successfully compressed result until a fresh parse matches.
	dup := readDoc(d.name, b, d.env.id, d.entry)
	check(dup.env.header == d.env.header && dup.version == d.version && dup.dataVersion == d.dataVersion && bytes.Equal(dup.raw, raw), "导出复读校验失败，已取消下载")
	for _, p := range d.edits {
		if int(p.size) != len(p.data) {
			d.verify(dup.view)
			break
		}
	}
	if !d.system {
		for i := 0; i < 3; i++ {
			s := dup.slots().at(i)
			if dup.num(s.get("Active")) != 0 {
				dup.inspectBox(s, false)
				dup.inspectBox(s, true)
			}
		}
	}
	return b
}

type bundle struct {
	original []byte
	file     string
	z        *zip.Reader
	docs     []*document
	title    string
}

func readEntry(f *zip.File, limit int) []byte {
	check(f.UncompressedSize64 <= uint64(limit), "压缩包条目超过大小限制")
	r, err := f.Open()
	check(err == nil, "无法读取 %s，请确认是解密 ZIP", f.Name)
	defer r.Close()
	b, err := io.ReadAll(io.LimitReader(r, int64(limit)+1))
	check(err == nil && len(b) <= limit && uint64(len(b)) == f.UncompressedSize64 && crc32.ChecksumIEEE(b) == f.CRC32, "ZIP 条目校验失败 %s", f.Name)
	return b
}
func openBundle(file string, b []byte, id uint64) *bundle {
	check(len(b) > 0 && len(b) <= maxInput, "请选择小于 256 MiB 的 BIN 或 ZIP 文件")
	file = path.Base(strings.ReplaceAll(file, "\\", "/"))
	a := &bundle{original: b, file: file}
	if !bytes.HasPrefix(b, []byte("PK")) {
		a.docs = []*document{readDoc(file, b, id, 0)}
		return a
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	check(err == nil, "ZIP 中央目录损坏或格式不受支持")
	check(len(z.File) <= 4096, "ZIP 文件条目过多")
	a.z = z
	var total uint64
	seen := map[string]bool{}
	var choices []int
	garlic := false
	for i, f := range z.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, "\\", "/"))
		clean := path.Clean(name)
		check(strings.TrimSuffix(name, "/") == clean && f.Mode()&fs.ModeSymlink == 0, "ZIP 包含不规范路径或符号链接")
		check(!seen[name] && !strings.HasPrefix(name, "/") && !strings.Contains("/"+name+"/", "/../") && !strings.ContainsAny(name, "\x00:") && f.Flags&1 == 0, "ZIP 存在重复、不安全或加密的条目")
		seen[name] = true
		check(f.UncompressedSize64 <= maxInput && f.CompressedSize64 <= maxInput, "文件体积超出限制")
		total += f.UncompressedSize64
		check(total <= 512<<20, "ZIP 展开后超过 512 MiB")
		switch path.Base(name) {
		case "chives.json":
			var meta struct {
				Title    string `json:"title_id"`
				Platform string `json:"platform"`
			}
			raw := readEntry(f, 1<<20)
			check(json.Unmarshal(raw, &meta) == nil && meta.Title != "" && strings.EqualFold(meta.Platform, "PS5"), "Garlic 元数据无效或不是 PS5 解密备份")
			garlic = true
			if meta.Title != "" {
				if a.title != "" {
					check(a.title == meta.Title, "请只放入同一款游戏的解密存档")
				}
				a.title = meta.Title
			}
		case "data001slot.bin", "data00-1.bin":
			choices = append(choices, i)
		default:
			// Check untouched attachments too. Never extract a pathname to disk.
			r, err := f.Open()
			check(err == nil, "无法读取附件 %s", f.Name)
			h := crc32.NewIEEE()
			n, err := io.Copy(h, io.LimitReader(r, int64(f.UncompressedSize64)+1))
			r.Close()
			check(err == nil && n == int64(f.UncompressedSize64) && h.Sum32() == f.CRC32, "ZIP 附件校验失败 %s", f.Name)
		}
	}
	check(len(choices) > 0 && len(choices) <= 4, "ZIP 里没有找到 data001Slot.bin 或 data00-1.bin，或包含太多组存档。请导入单份解密备份。")
	for _, i := range choices {
		f := z.File[i]
		raw := readEntry(f, maxInput)
		d := readDoc(path.Base(strings.ReplaceAll(f.Name, "\\", "/")), raw, id, i)
		check(d.system == strings.EqualFold(d.name, "data00-1.bin"), "文件名和存档类型不一致")
		check(!garlic || !d.env.pc(), "Garlic 元数据和存档平台标志冲突")
		check(len(a.docs) == 0 || a.docs[0].env.pc() == d.env.pc(), "不能混合 PC 与 PS5 文件")
		a.docs = append(a.docs, d)
	}
	return a
}
func (a *bundle) export() []byte {
	if a.z == nil {
		return a.docs[0].output()
	}
	replacements := map[int][]byte{}
	for _, d := range a.docs {
		v := d.output()
		if len(d.edits) > 0 {
			replacements[d.entry] = v
		}
	}
	if len(replacements) == 0 {
		return a.original
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	must(zw.SetComment(a.z.Comment))
	for i, f := range a.z.File {
		data, changed := replacements[i]
		if !changed {
			must(zw.Copy(f))
			continue
		}
		hdr := f.FileHeader
		check(hdr.Method == zip.Store || hdr.Method == zip.Deflate, "不支持这份 ZIP 的压缩方式")
		check(hdr.ReaderVersion < 45, "暂不重写 ZIP64 格式的存档条目")
		block := data
		if hdr.Method == zip.Deflate {
			var v bytes.Buffer
			w, _ := flate.NewWriter(&v, 5)
			_, err := w.Write(data)
			must(err)
			must(w.Close())
			block = v.Bytes()
		}
		hdr.CRC32 = crc32.ChecksumIEEE(data)
		hdr.UncompressedSize64 = uint64(len(data))
		hdr.UncompressedSize = uint32(len(data))
		hdr.CompressedSize64 = uint64(len(block))
		hdr.CompressedSize = uint32(len(block))
		w, err := zw.CreateRaw(&hdr)
		must(err)
		_, err = w.Write(block)
		must(err)
	}
	must(zw.Close())
	b := buf.Bytes()
	check(len(b) <= maxInput, "生成 ZIP 超过大小限制")
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	must(err)
	check(len(z.File) == len(a.z.File) && z.Comment == a.z.Comment, "ZIP 目录校验失败")
	for i, f := range z.File {
		of := a.z.File[i]
		check(f.Name == of.Name && f.Method == of.Method, "ZIP 路径或压缩方式发生变化")
		if v, ok := replacements[i]; ok {
			check(bytes.Equal(readEntry(f, maxInput), v), "ZIP 写入复核失败")
		} else {
			old, err := of.OpenRaw()
			must(err)
			newR, err := f.OpenRaw()
			must(err)
			check(f.CRC32 == of.CRC32 && f.CompressedSize64 == of.CompressedSize64 && f.UncompressedSize64 == of.UncompressedSize64 && sameStreams(old, newR), "ZIP 附件与原件不符")
		}
	}
	return b
}
func sameStreams(a, b io.Reader) bool {
	x, y := make([]byte, 32768), make([]byte, 32768)
	for {
		n, e := io.ReadFull(a, x)
		m, f := io.ReadFull(b, y)
		if n != m || e != f || !bytes.Equal(x[:n], y[:m]) {
			return false
		}
		if e != nil {
			return e == io.EOF || e == io.ErrUnexpectedEOF
		}
	}
}
func must(e error) {
	if e != nil {
		panic(fmt.Sprintf("读写失败，%v", e))
	}
}
