package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"
)

const version = "0.1.0"
const idx = "0"

type profile struct{ name, cpu, mem, res string }

var profiles = []profile{{"Eco", "2", "2048", "1280,720,160"}, {"Balanced", "4", "4096", "1920,1080,240"}}

func (p profile) args() []string {
	return []string{"modify", "--index", idx, "--cpu", p.cpu, "--memory", p.mem, "--resolution", p.res, "--root", "0", "--autorotate", "1"}
}

type instance struct {
	index      int
	title      string
	hwnd, bind uint64
	running    bool
	pid, vmPID uint32
}

func parseList(s string) []instance {
	var out []instance
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		p := strings.Split(strings.TrimSpace(l), ",")
		if len(p) < 7 {
			continue
		}
		n, e := strconv.Atoi(strings.TrimSpace(p[0]))
		if e != nil || n < 0 || n == 99999 {
			continue
		}
		h, e1 := strconv.ParseUint(strings.TrimSpace(p[2]), 10, 64)
		b, e2 := strconv.ParseUint(strings.TrimSpace(p[3]), 10, 64)
		a := strings.TrimSpace(p[4])
		if a != "0" && a != "1" {
			continue
		}
		parsePID := func(t string) uint32 { v, _ := strconv.ParseUint(strings.TrimSpace(t), 10, 32); return uint32(v) }
		if e1 != nil {
			h = 0
		}
		if e2 != nil {
			b = 0
		}
		out = append(out, instance{n, p[1], h, b, a == "1", parsePID(p[5]), parsePID(p[6])})
	}
	return out
}
func target(xs []instance) (instance, error) {
	for _, x := range xs {
		if x.index == 0 {
			return x, nil
		}
	}
	return instance{}, errors.New("Instance 0 tidak ditemukan. Buat instance default di LDPlayer resmi terlebih dahulu.")
}
func active(x instance) bool { return x.running || x.pid > 0 || x.vmPID > 0 || x.hwnd > 0 }
func otherActive(xs []instance) bool {
	for _, x := range xs {
		if x.index != 0 && active(x) {
			return true
		}
	}
	return false
}
func adbSuccess(out string) bool {
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		if strings.TrimSpace(l) == "Success" {
			return true
		}
	}
	return false
}
func validPackage(s string) bool {
	if len(s) == 0 || len(s) > 255 || !strings.Contains(s, ".") {
		return false
	}
	for _, p := range strings.Split(s, ".") {
		if len(p) == 0 {
			return false
		}
		for i, c := range p {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_' || (i > 0 && c >= '0' && c <= '9')) {
				return false
			}
		}
	}
	return true
}
func apkInfo(path string) (string, error) {
	if !strings.HasSuffix(strings.ToLower(path), ".apk") {
		return "", errors.New("Pilih satu file .apk, bukan .apks atau .xapk.")
	}
	z, e := zip.OpenReader(path)
	if e != nil {
		return "", fmt.Errorf("APK tidak valid: %w", e)
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != "AndroidManifest.xml" {
			continue
		}
		if f.UncompressedSize64 > 8<<20 {
			return "", errors.New("Manifest APK terlalu besar.")
		}
		r, e := f.Open()
		if e != nil {
			return "", e
		}
		b, e := io.ReadAll(io.LimitReader(r, 8<<20+1))
		r.Close()
		if e != nil {
			return "", e
		}
		if len(b) > 8<<20 {
			return "", errors.New("Manifest APK terlalu besar.")
		}
		return manifestPackage(b), nil
	}
	return "", errors.New("AndroidManifest.xml tidak ditemukan.")
}
func manifestPackage(b []byte) string {
	if bytes.HasPrefix(bytes.TrimSpace(b), []byte("<")) {
		var v struct {
			Package string `xml:"package,attr"`
		}
		if xml.Unmarshal(b, &v) == nil && validPackage(v.Package) {
			return v.Package
		}
		return ""
	}
	if len(b) < 8 || binary.LittleEndian.Uint16(b[:2]) != 3 {
		return ""
	}
	var pool []string
	for pos := int(binary.LittleEndian.Uint16(b[2:4])); pos >= 8 && pos+8 <= len(b); {
		typ := binary.LittleEndian.Uint16(b[pos:])
		head := int(binary.LittleEndian.Uint16(b[pos+2:]))
		n := int(binary.LittleEndian.Uint32(b[pos+4:]))
		if head < 8 || n < head || n > len(b)-pos {
			return ""
		}
		c := b[pos : pos+n]
		if typ == 1 {
			pool = readPool(c, head)
		}
		at := func(k uint32) string {
			if uint64(k) < uint64(len(pool)) {
				return pool[k]
			}
			return ""
		}
		if typ == 0x102 && head >= 16 && head+20 <= len(c) {
			ext := c[head:]
			if at(binary.LittleEndian.Uint32(ext[4:])) == "manifest" {
				start := int(binary.LittleEndian.Uint16(ext[8:]))
				size := int(binary.LittleEndian.Uint16(ext[10:]))
				count := int(binary.LittleEndian.Uint16(ext[12:]))
				if start < 20 || size < 20 || start > len(ext) || count > (len(ext)-start)/size {
					return ""
				}
				for j := 0; j < count; j++ {
					a := ext[start+j*size:]
					if at(binary.LittleEndian.Uint32(a[4:])) != "package" {
						continue
					}
					p := at(binary.LittleEndian.Uint32(a[8:]))
					if p == "" && a[15] == 3 {
						p = at(binary.LittleEndian.Uint32(a[16:]))
					}
					if validPackage(p) {
						return p
					}
					return ""
				}
			}
		}
		pos += n
	}
	return ""
}
func readPool(c []byte, head int) []string {
	if head < 28 || len(c) < head {
		return nil
	}
	count := int(binary.LittleEndian.Uint32(c[8:]))
	start := int(binary.LittleEndian.Uint32(c[20:]))
	utf8 := binary.LittleEndian.Uint32(c[16:])&0x100 != 0
	if count < 0 || count > (len(c)-head)/4 || start < head+count*4 || start > len(c) {
		return nil
	}
	out := make([]string, count)
	for i := range out {
		off := int(binary.LittleEndian.Uint32(c[head+i*4:]))
		if off < 0 || off >= len(c)-start {
			continue
		}
		p := c[start+off:]
		if utf8 {
			_, k, ok := len8(p)
			if !ok {
				continue
			}
			n, j, ok := len8(p[k:])
			if ok && n <= len(p)-k-j {
				out[i] = string(p[k+j : k+j+n])
			}
		} else {
			if len(p) < 2 {
				continue
			}
			n := int(binary.LittleEndian.Uint16(p))
			k := 2
			if n&0x8000 != 0 {
				if len(p) < 4 {
					continue
				}
				n = ((n & 0x7fff) << 16) | int(binary.LittleEndian.Uint16(p[2:]))
				k = 4
			}
			if n < 0 || n > (len(p)-k)/2 {
				continue
			}
			v := make([]uint16, n)
			for j := range v {
				v[j] = binary.LittleEndian.Uint16(p[k+2*j:])
			}
			out[i] = string(utf16.Decode(v))
		}
	}
	return out
}
func len8(b []byte) (int, int, bool) {
	if len(b) == 0 {
		return 0, 0, false
	}
	if b[0]&0x80 == 0 {
		return int(b[0]), 1, true
	}
	if len(b) < 2 {
		return 0, 0, false
	}
	return int(b[0]&0x7f)<<8 | int(b[1]), 2, true
}
