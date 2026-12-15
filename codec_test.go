package main

import (
	"bytes"
	"os"
	"testing"
)

func fixture() []byte {
	a, e := os.ReadFile("testdata/empty_user_save.bin")
	if e != nil {
		panic(e)
	}
	return a
}
func TestCodec(t *testing.T) {
	a := fixture()
	e, r := decode(a, 1)
	t.Log(len(r), e.header, hash("_Data"), hash("CharName"))
	b := e.encode(r)
	_, c := decode(b, 1)
	if !bytes.Equal(c, r) {
		t.Fatal("Mandarin")
	}
}
