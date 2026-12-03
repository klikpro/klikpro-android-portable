package main

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestList(t *testing.T) {
	x := parseList("0,LDPlayer,203,170,1,7456,3500,1280,720,160\r\n1,other,0,0,0,-1,-1\n99999,desktop,1,1,1,1,1\nfoo\n")
	if len(x) != 2 || !active(x[0]) || active(x[1]) || otherActive(x) {
		t.Fatal(x)
	}
	if _, e := target(x[1:]); e == nil {
		t.Fatal("wrong target")
	}
	if !otherActive([]instance{{index: 2, pid: 3}}) {
		t.Fatal("missed starting VM")
	}
}
func TestProfiles(t *testing.T) {
	for _, p := range profiles {
		a := p.args()
		if a[2] != "0" || p.mem == "3072" {
			t.Fatal(a)
		}
	}
}
func TestSuccess(t *testing.T) {
	if !adbSuccess("Performing Streamed Install\r\nSuccess\r\n") || adbSuccess("Failure [not Success]") {
		t.Fatal("bad success detection")
	}
}
func TestManifestText(t *testing.T) {
	if got := manifestPackage([]byte(`<manifest package="com.klikpro.test"></manifest>`)); got != "com.klikpro.test" {
		t.Fatal(got)
	}
	if validPackage("com.foo;bad") || validPackage("1.com") {
		t.Fatal("accepted invalid package")
	}
}
func TestBinaryManifest(t *testing.T) {
	put16 := func(b []byte, i int, v uint16) { binary.LittleEndian.PutUint16(b[i:], v) }
	put32 := func(b []byte, i int, v uint32) { binary.LittleEndian.PutUint32(b[i:], v) }
	p := make([]byte, 40)
	put16(p, 0, 1)
	put16(p, 2, 28)
	put32(p, 8, 3)
	put32(p, 16, 0x100)
	put32(p, 20, 40)
	for i, s := range []string{"manifest", "package", "com.klikpro.test"} {
		put32(p, 28+i*4, uint32(len(p)-40))
		p = append(p, byte(len(s)), byte(len(s)))
		p = append(p, []byte(s)...)
		p = append(p, 0)
	}
	for len(p)%4 != 0 {
		p = append(p, 0)
	}
	put32(p, 4, uint32(len(p)))
	a := make([]byte, 56)
	put16(a, 0, 0x102)
	put16(a, 2, 16)
	put32(a, 4, 56)
	put32(a, 20, 0)
	put16(a, 24, 20)
	put16(a, 26, 20)
	put16(a, 28, 1)
	put32(a, 40, 1)
	put32(a, 44, 2)
	a[51] = 3
	put32(a, 52, 2)
	b := make([]byte, 8)
	put16(b, 0, 3)
	put16(b, 2, 8)
	b = append(b, p...)
	b = append(b, a...)
	put32(b, 4, uint32(len(b)))
	if got := manifestPackage(b); got != "com.klikpro.test" {
		t.Fatal(got)
	}
	for i := 0; i < len(b); i++ {
		_ = manifestPackage(b[:i])
	}
}
func TestAPK(t *testing.T) {
	p := filepath.Join(t.TempDir(), "test.apk")
	f, e := os.Create(p)
	if e != nil {
		t.Fatal(e)
	}
	w := zip.NewWriter(f)
	a, _ := w.Create("AndroidManifest.xml")
	a.Write([]byte(`<manifest package="com.test.apk"/>`))
	w.Close()
	f.Close()
	if got, e := apkInfo(p); e != nil || got != "com.test.apk" {
		t.Fatal(got, e)
	}
	if _, e := apkInfo(p + "s"); e == nil {
		t.Fatal("accepted wrong extension")
	}
}
