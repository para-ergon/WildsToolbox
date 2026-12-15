// SPDX-License-Identifier: GPL-3.0
// Wilds Toolbox. Serve compiled-in resources only to a loopback, per-process session.
package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed ui/*
var front embed.FS

type server struct {
	visited      atomic.Bool
	mu           sync.Mutex
	session      *session
	origin, base string
	last         atomic.Int64
	online       atomic.Int64
	counter      uint64
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
	w.Header().Set("Cache-Control", "no-store")
	if r.Host != strings.TrimPrefix(s.origin, "http://") || !strings.HasPrefix(r.URL.Path, s.base) || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != s.origin) {
		http.NotFound(w, r)
		return
	}
	target := strings.TrimPrefix(r.URL.Path, s.base)
	s.visited.Store(true)
	s.last.Store(time.Now().Unix())
	if r.Method == "GET" {
		if target == "alive" {
			c := http.NewResponseController(w)
			if err := c.SetWriteDeadline(time.Time{}); err != nil {
				http.Error(w, "stream unavailable", 503)
				return
			}
			w.Header().Set("Content-Type", "text/event-stream")
			s.online.Add(1)
			defer s.online.Add(-1)
			defer func() { s.last.Store(time.Now().Unix()) }()
			t := time.NewTicker(25 * time.Second)
			defer t.Stop()
			for {
				if _, err := io.WriteString(w, ": connected\n\n"); err != nil || c.Flush() != nil {
					return
				}
				select {
				case <-r.Context().Done():
					return
				case <-t.C:
				}
			}
		}
		if target == "" {
			target = "index.html"
		}
		var a []byte
		var err error
		switch target {
		case "items.json", "equipment.json", "wardrobe.json", "dyes.json":
			a, err = assets.ReadFile("data/" + target)
		case "index.html", "style.css", "app.js", "closet.js", "mark.svg":
			a, err = front.ReadFile("ui/" + target)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", map[string]string{".js": "text/javascript; charset=utf-8", ".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".json": "application/json", ".svg": "image/svg+xml"}[filepath.Ext(target)])
		if target != "index.html" {
			w.Header().Set("Cache-Control", "private, max-age=86400, immutable")
		}
		w.Write(a)
		return
	}
	if r.Method != "POST" || r.Header.Get("X-Wilds") != "1" {
		http.NotFound(w, r)
		return
	}
	if target == "ping" {
		w.WriteHeader(204)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	defer func() {
		if e := recover(); e != nil {
			msg := fmt.Sprint(e)
			if _, ok := e.(runtime.Error); ok {
				msg = "文件数据越界或结构不兼容，本次操作已停止。"
			}
			w.WriteHeader(400)
			json.NewEncoder(w).Encode(objMap{"error": msg})
		}
	}()
	var result any
	if target == "open" || target == "reference" {
		b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxInput))
		check(err == nil, "读取失败，文件上限为 256 MiB")
		id, _ := strconv.ParseUint(r.Header.Get("X-Steam"), 10, 64)
		if target == "reference" {
			check(s.session != nil, "请先打开要编辑的角色存档")
			rev, parseErr := strconv.ParseUint(r.Header.Get("X-Revision"), 10, 64)
			check(parseErr == nil && rev == s.session.rev, "当前操作已过期")
			other := openBundle(r.URL.Query().Get("name"), b, id)
			refs := readReferences(other)
			check(len(refs) > 0, "参考存档内没有可识别的角色换装数据")
			s.session.references = refs
			returnJSON := []string{}
			for _, x := range refs {
				returnJSON = append(returnJSON, x.label)
			}
			json.NewEncoder(w).Encode(returnJSON)
			return
		}
		s.counter++
		n := &session{bundle: openBundle(r.URL.Query().Get("name"), b, id), rev: s.counter * 1000000}
		result = n.state(request{Doc: -1})
		s.session = n
	} else {
		n := s.session
		check(n != nil, "没有打开的存档")
		var c request
		err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&c)
		check(err == nil, "请求参数不正确")
		if target != "state" {
			check(c.Rev == n.rev, "当前操作已过期，请刷新")
		}
		switch target {
		case "state":
			result = n.state(c)
		case "close":
			s.session = nil
			result = true
		case "change":
			previous := *n
			previous.history = append([]command(nil), n.history...)
			prevMap := make([]changes, len(n.docs))
			for i, d := range n.docs {
				prevMap[i] = d.edits
			}
			defer func() {
				if e := recover(); e != nil {
					*n = previous
					for i, d := range n.docs {
						d.edits = prevMap[i]
					}
					panic(e)
				}
			}()
			n.run(c)
			result = n.state(c)
		case "tree", "more", "wardrobe":
			check(c.Doc >= 0 && c.Doc < len(n.docs), "请选择存档")
			d := n.docs[c.Doc]
			if target == "wardrobe" {
				result = d.wardrobe(d.slot(c.Slot))
			} else if target == "more" {
				result = d.more(d.slot(c.Slot))
			} else {
				result = d.branch(c)
			}
		case "export":
			var b []byte
			if c.Mode == "bin" {
				check(c.Doc >= 0 && c.Doc < len(n.docs), "请选择存档")
				b = n.docs[c.Doc].output()
			} else {
				b = n.export()
			}
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Header().Set("Content-Length", strconv.Itoa(len(b)))
			w.Write(b)
			return
		default:
			panic("请求无效")
		}
	}
	json.NewEncoder(w).Encode(result)
}
func openWindow(url string) bool {
	for _, dir := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		for _, exe := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
			if os.Getenv(dir) == "" {
				continue
			}
			name := filepath.Join(os.Getenv(dir), exe)
			if _, e := os.Stat(name); e == nil {
				if exec.Command(name, "--app="+url, "--window-size=1290,840").Start() == nil {
					return true
				}
			}
		}
	}
	return openDefault(url)
}
func openDefault(url string) bool {
	if runtime.GOOS == "windows" {
		return exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "rundll32.exe"), "url.dll,FileProtocolHandler", url).Start() == nil
	}
	return exec.Command("xdg-open", url).Start() == nil
}
func main() {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	var key [20]byte
	if _, err = rand.Read(key[:]); err != nil {
		log.Fatal(err)
	}
	s := &server{origin: "http://" + l.Addr().String(), base: "/" + hex.EncodeToString(key[:]) + "/"}
	url := s.origin + s.base
	fmt.Println(url)
	s.last.Store(time.Now().Unix())
	web := &http.Server{Handler: s, ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 100 * time.Second, WriteTimeout: 180 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 8192}
	if len(os.Args) < 2 || os.Args[1] != "--serve" {
		go func() {
			if len(os.Args) >= 2 && os.Args[1] == "--browser" {
				openDefault(url)
			} else if !openWindow(url) {
				log.Printf("请打开本机链接 %s", url)
			}
			// Fall back to the default browser if app mode never connected.
			time.Sleep(15 * time.Second)
			if !s.visited.Load() {
				openDefault(url)
			}
			for range time.Tick(10 * time.Second) {
				if s.online.Load() == 0 && time.Now().Unix()-s.last.Load() > 240 {
					web.Close()
					return
				}
			}
		}()
	}
	web.Serve(l)
}
