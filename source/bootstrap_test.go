package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBootstrapZIP(t *testing.T, path string, entries map[string]string) string {
	t.Helper()
	if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
	file,err:=os.Create(path);if err!=nil{t.Fatal(err)}
	zw:=zip.NewWriter(file)
	for name,content:=range entries {
		w,err:=zw.Create(name);if err!=nil{t.Fatal(err)}
		if _,err=w.Write([]byte(content));err!=nil{t.Fatal(err)}
	}
	if err=zw.Close();err!=nil{t.Fatal(err)}
	if err=file.Close();err!=nil{t.Fatal(err)}
	b,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)}
	h:=sha256.Sum256(b);return hex.EncodeToString(h[:])
}

func TestBootstrapLongWindowsPathAndRetry(t *testing.T) {
	root:=filepath.Join(t.TempDir(),"Users","Administrator","Downloads","KlikproAndroid-OneClick-Windows-x64")
	work:=filepath.Join(root,"Engine",".setup-temp")
	old:=filepath.Join(work,"tools-unpack","cmdline-tools","bin")
	if err:=os.MkdirAll(old,0700);err!=nil{t.Fatal(err)}
	dest:=filepath.Join(root,"Engine","SDK","cmdline-tools","latest")
	if err:=os.MkdirAll(dest,0700);err!=nil{t.Fatal(err)}
	if err:=os.WriteFile(filepath.Join(dest,"partial.txt"),[]byte("keep"),0600);err!=nil{t.Fatal(err)}
	nested:="lib/external/com/google/guava/listenablefuture/9999.0-empty-to-avoid-conflict-with-guava/listenablefuture-9999.0-empty-to-avoid-conflict-with-guava.jar"
	archive:=filepath.Join(work,"cmdline-tools.zip")
	hash:=writeBootstrapZIP(t,archive,map[string]string{
		"cmdline-tools/bin/sdkmanager.bat":"sdk",
		"cmdline-tools/bin/avdmanager.bat":"avd",
		"cmdline-tools/source.properties":"Pkg.Revision=1",
		"cmdline-tools/"+nested:"jar",
	})
	longFile:=filepath.Join(dest,filepath.FromSlash(nested))
	if len(longFile)<=260 {t.Fatalf("test path too short: %d",len(longFile))}
	if err:=installBootstrap(root,"tools",strings.Repeat("0",64));err==nil{t.Fatal("wrong SHA256 accepted")}
	if !regularFile(archive)||!regularFile(filepath.Join(dest,"partial.txt")){t.Fatal("failed check modified existing files")}
	if err:=installBootstrap(root,"tools",hash);err!=nil{t.Fatal(err)}
	b,err:=os.ReadFile(longFile);if err!=nil||string(b)!="jar"{t.Fatalf("long path extraction: %q %v",b,err)}
	if _,err:=os.Stat(archive);!os.IsNotExist(err){t.Fatal("successful archive not cleaned")}
	if !regularFile(filepath.Join(dest,"bin","sdkmanager.bat")){t.Fatal("SDK manager missing")}
	matches,err:=filepath.Glob(filepath.Join(work,"previous-tools-*","component","partial.txt"))
	if err!=nil||len(matches)!=1{t.Fatalf("previous incomplete component not preserved: %v %v",matches,err)}
}
func TestBootstrapRejectsUnsafeEntries(t *testing.T) {
	for _,name:=range []string{"../escape","/absolute","a/../escape","x:stream","bad\\entry","trailing. /bad"}{
		t.Run(strings.ReplaceAll(name,"/","_"),func(t *testing.T){
			root:=t.TempDir()
			archive:=filepath.Join(root,"bad.zip")
			hash:=writeBootstrapZIP(t,archive,map[string]string{name:"bad"})
			dest:=filepath.Join(root,"stage")
			if err:=os.MkdirAll(dest,0700);err!=nil{t.Fatal(err)}
			if err:=extractVerifiedZIP(archive,dest,hash);err==nil{t.Fatalf("unsafe name accepted: %q",name)}
		})
	}
}
