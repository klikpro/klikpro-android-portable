package main

import (
	"archive/zip"
	"encoding/binary"
	"os"
	"strings"
	"path/filepath"
	"testing"
)

func TestOwnAVD(t *testing.T) {
	if !ownAVD("Klikpro_API34\r\nOK\r\n") || ownAVD("other\nOK") || ownAVD("error: device offline") { t.Fatal("device identity") }
}
func TestProfiles(t *testing.T) {
	for _, p := range profiles {
		a := p.args()
		if a[0] != "-avd" || a[1] != avdName || a[2] != "-port" || a[3] != "5580" { t.Fatal(a) }
		m := map[string]string{}
		for i := 0; i < len(a)-1; i++ { m[a[i]] = a[i+1] }
		if m["-accel"] != "on" || m["-gpu"] != "host" || m["-memory"] != p.mem { t.Fatal(a) }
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

func TestPrepareStartup(t *testing.T) {
	cases := []struct {
		name string
		initial, complete, setupError bool
		wantSetup, wantBoot int
		wantError bool
	}{
		{"ready",true,true,false,0,1,false},
		{"first setup",false,true,false,1,1,false},
		{"failed setup",false,false,true,1,0,true},
		{"incomplete setup",false,false,false,1,0,true},
	}
	for _, tc := range cases {
		t.Run(tc.name,func(t *testing.T){
			isReady, setups, boots := tc.initial,0,0
			err:=prepareStartup(func()bool{return isReady},func()error{
				setups++
				if tc.setupError{return os.ErrPermission}
				isReady=tc.complete
				return nil
			},func()error{boots++;return nil})
			if setups!=tc.wantSetup||boots!=tc.wantBoot||(err!=nil)!=tc.wantError {
				t.Fatalf("setup=%d boot=%d err=%v",setups,boots,err)
			}
		})
	}
}
func TestEmbeddedSetup(t *testing.T) {
	if len(embeddedSetup)<1024 || !strings.Contains(string(embeddedSetup),"--licenses") ||
		!strings.Contains(string(embeddedSetup),"Get-VerifiedArchive") {
		t.Fatal("embedded official SDK setup missing")
	}
	if strings.Contains(string(embeddedSetup),"Read-Host 'Press Enter") {
		t.Fatal("setup must return automatically")
	}
}

func TestSetupChecksumRegression(t *testing.T) {
	s:=string(embeddedSetup)
	for _, want:=range []string{"Invoke-RestMethod -Uri $jdkApi", "api.adoptium.net/v3/assets/latest/21/hotspot", "$pkg.checksum", "Get-VerifiedArchive $pkg.Url $archive $pkg.Hash", "BOOTSTRAP VERIFIED", "setup-error.txt"} {
		if !strings.Contains(s,want){t.Fatalf("setup regression: missing %s",want)}
	}
	if strings.Contains(s,"$hashResponse.Content") || strings.Contains(s,"aka.ms/download-jdk") {t.Fatal("obsolete JDK checksum lookup")}
}

func TestNativeBootstrapScript(t *testing.T) {
	s:=string(embeddedSetup)
	if strings.Contains(s,"Expand-Archive") || strings.Contains(s,"Remove-Item -LiteralPath $extract") {
		t.Fatal("legacy long-path-sensitive extraction")
	}
	for _,want:=range []string{"Install-BootstrapComponent 'jdk' $pkg.Hash","Install-BootstrapComponent 'tools' $toolsHash","--bootstrap-install","$p.ExitCode"} {
		if !strings.Contains(s,want){t.Fatalf("native bootstrap missing %s",want)}
	}
}
