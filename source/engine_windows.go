//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"sync"
	"unsafe"
)

type config struct {
	Profile int `json:"profile"`
	AutoFullscreen bool `json:"auto_fullscreen"`
}
func baseDir() string {
	p,e:=os.Executable(); if e!=nil { return "." }; return filepath.Dir(p)
}
func local(parts ...string) string { return filepath.Join(append([]string{baseDir()},parts...)...) }
func sdk() string { return local("Engine","SDK") }
func emuPath() string { return filepath.Join(sdk(),"emulator","emulator.exe") }
func adbPath() string { return filepath.Join(sdk(),"platform-tools","adb.exe") }
func avdHome() string { return local("Data","avd") }
func avdDir() string { return filepath.Join(avdHome(),avdName+".avd") }
func imageDir() string { return filepath.Join(sdk(),"system-images","android-34","google_apis","x86_64") }
func exists(p string) bool { s,e:=os.Stat(p);return e==nil && !s.IsDir() }
func installed() bool {
	return exists(emuPath()) && exists(adbPath()) && exists(filepath.Join(imageDir(),"system.img")) &&
		exists(filepath.Join(avdDir(),"config.ini")) && exists(filepath.Join(avdHome(),avdName+".ini"))
}
func loadConfig() config {
	c:=config{AutoFullscreen:true}; if b,e:=os.ReadFile(local("config.json"));e==nil {_=json.Unmarshal(b,&c)}
	if c.Profile<0 || c.Profile>=len(profiles) {c.Profile=0}; return c
}
func saveConfig(c config) error {
	b,e:=json.MarshalIndent(c,"","  ");if e!=nil{return e}; p:=local("config.json")
	if e=os.WriteFile(p+".tmp",b,0600);e!=nil{return e}; return os.Rename(p+".tmp",p)
}
func sdkEnv() []string {
	m:=map[string]string{
		"ANDROID_HOME":sdk(),"ANDROID_SDK_ROOT":sdk(),"ANDROID_AVD_HOME":avdHome(),
		"ANDROID_USER_HOME":local("Data","android-home"),"ANDROID_EMULATOR_HOME":local("Data","android-home"),
		"ANDROID_SDK_HOME":local("Data"),"ANDROID_ADB_SERVER_PORT":"5037",
	}
	var out []string
	for _,v:=range os.Environ() {
		key,_,ok:=strings.Cut(v,"=")
		if _,override:=m[strings.ToUpper(key)];ok&&override {continue}
		if strings.EqualFold(key,"ADB_SERVER_SOCKET") || strings.EqualFold(key,"ADB_SERVER_PORT") {continue}
		out=append(out,v)
	}
	for key,value:=range m {out=append(out,key+"="+value)};return out
}
func runRaw(exe string, timeout time.Duration, args ...string) ([]byte,string,error) {
	ctx,cancel:=context.WithTimeout(context.Background(),timeout);defer cancel()
	cmd:=exec.CommandContext(ctx,exe,args...);cmd.Dir=filepath.Dir(exe);cmd.Env=sdkEnv();cmd.WaitDelay=2*time.Second
	cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true,CreationFlags:0x08000000}
	var o,e bytes.Buffer;cmd.Stdout=&o;cmd.Stderr=&e;err:=cmd.Run()
	if ctx.Err()!=nil {err=fmt.Errorf("batas waktu %s terlampaui",timeout)}
	return o.Bytes(),strings.TrimSpace(e.String()),err
}
func runText(exe string, timeout time.Duration, args ...string)(string,error){
	o,s,e:=runRaw(exe,timeout,args...);out:=strings.TrimSpace(string(o))
	if s!=""{if out!=""{out+="\n"};out+=s}
	if e!=nil{return out,fmt.Errorf("%s: %w (%s)",filepath.Base(exe),e,out)};return out,nil
}
func requireInstalled() error {
	if !installed(){return errors.New("Engine belum siap. Klik Setup Android untuk mengunduh komponen resmi Google.")};return nil
}
func portUsed(p string) bool {
	c,e:=net.DialTimeout("tcp","127.0.0.1:"+p,350*time.Millisecond)
	if e==nil {c.Close();return true};return false
}
func running() bool { return portUsed("5580") || portUsed("5581") || findWindow().hwnd!=0 }
func verifyAVD() error {
	if e:=requireInstalled();e!=nil{return e}
	out,e:=runText(adbPath(),5*time.Second,"-s",serial,"emu","avd","name")
	if e!=nil||!ownAVD(out){return fmt.Errorf("Perangkat Klikpro belum terverifikasi di %s. Output: %s",serial,out)}
	return nil
}
func ready(c config)(instance,error) {
	if e:=verifyAVD();e!=nil{return instance{},e}
	x:=findWindow(); if x.hwnd==0{return x,errors.New("Jendela engine lokal belum terverifikasi. Tidak mengendalikan perangkat lain.")}
	s,e:=runText(adbPath(),5*time.Second,"-s",serial,"shell","getprop","sys.boot_completed")
	if e!=nil||strings.TrimSpace(s)!="1" {return x,errors.New("Android masih boot atau ADB belum siap.")}
	return x,nil
}
func adbReady(c config)(string,error){if _,e:=ready(c);e!=nil{return "",e};return adbPath(),nil}
func adb(c config,timeout time.Duration,args ...string)(string,error){
	p,e:=adbReady(c);if e!=nil{return "",e};return runText(p,timeout,append([]string{"-s",serial},args...)...)
}
func setIni(path string, values map[string]string) error {
	b,e:=os.ReadFile(path);if e!=nil{return e}
	var lines []string;seen:=map[string]bool{}
	for _,l:=range strings.Split(strings.ReplaceAll(string(b),"\r\n","\n"),"\n"){
		key,_,ok:=strings.Cut(l,"=")
		if val,has:=values[strings.TrimSpace(key)];ok&&has{if !seen[strings.TrimSpace(key)] {lines=append(lines,strings.TrimSpace(key)+"="+val);seen[strings.TrimSpace(key)]=true};continue}
		if l!=""{lines=append(lines,l)}
	}
	for key,val:=range values{if !seen[key]{lines=append(lines,key+"="+val)}}
	if e=os.WriteFile(path+".tmp",[]byte(strings.Join(lines,"\n")+"\n"),0600);e!=nil{return e}
	return os.Rename(path+".tmp",path)
}
func configureAVD(p profile) error {
	r:=strings.Split(p.res,",")
	if len(r)!=3{return errors.New("Profil resolusi tidak valid")}
	if e:=setIni(filepath.Join(avdHome(),avdName+".ini"),map[string]string{"path":avdDir(),"path.rel":"avd/"+avdName+".avd"});e!=nil{return e}
	return setIni(filepath.Join(avdDir(),"config.ini"),map[string]string{
		"image.sysdir.1":"system-images/android-34/google_apis/x86_64/",
		"hw.cpu.ncore":p.cpu,"hw.ramSize":p.mem,"hw.lcd.width":r[0],"hw.lcd.height":r[1],"hw.lcd.density":r[2],
		"hw.initialOrientation":"landscape","showDeviceFrame":"no","skin.dynamic":"yes","skin.name":r[0]+"x"+r[1],"skin.path":"_no_skin",
		"hw.keyboard":"yes","hw.gpu.enabled":"yes","hw.gpu.mode":"host","hw.camera.front":"none","hw.camera.back":"none",
		"hw.audioInput":"no","hw.audioOutput":"no","fastboot.forceColdBoot":"yes","fastboot.forceFastBoot":"no",
		"hw.lcd.vsync":"30","disk.dataPartition.size":"8G",
	})
}
func checkAccel() error {
	if e:=requireInstalled();e!=nil{return e}
	out,e:=runText(emuPath(),20*time.Second,"-accel-check")
	if e!=nil{return e}
	n:=strings.ToLower(out)
	if !strings.Contains(n,"whpx") || !strings.Contains(n,"usable") || strings.Contains(n,"not usable") {
		return fmt.Errorf("WHPX belum siap. Aktifkan Windows Hypervisor Platform di Windows Features, VT-x/SVM di BIOS, restart. Output: %s",out)
	}
	return nil
}
func launch(c config) error {
	if e:=requireInstalled();e!=nil{return e}
	if running(){return errors.New("Port emulator 5580/5581 atau jendela Klikpro sudah aktif. Tutup emulator sebelumnya; tidak menjalankan instance kedua.")}
	if e:=checkAccel();e!=nil{return e}
	if e:=configureAVD(profiles[c.Profile]);e!=nil{return e}
	if _,e:=runText(adbPath(),20*time.Second,"start-server");e!=nil{return e}
	f,e:=dataFile("Logs",".engine.txt");if e!=nil{return e}
	logfile,e:=os.Create(f);if e!=nil{return e}
	cmd:=exec.Command(emuPath(),profiles[c.Profile].args()...)
	cmd.Dir=filepath.Dir(emuPath());cmd.Env=sdkEnv()
	cmd.Stdout=logfile;cmd.Stderr=logfile;cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true,CreationFlags:0x08000000}
	if e=cmd.Start();e!=nil{logfile.Close();return e}
	logfile.Close()
	go func(){_ = cmd.Wait()}()
	report("Engine log: "+f)
	return nil
}
func waitReady(c config,limit time.Duration)(instance,error){
	end:=time.Now().Add(limit)
	for time.Now().Before(end){if x,e:=ready(c);e==nil{return x,nil};time.Sleep(2*time.Second)}
	return instance{},errors.New("Boot belum terkonfirmasi. Lihat Logs/*.engine.txt; jika jendela Android masih aktif, gunakan Cek status atau tutup jendelanya.")
}
// Create a real interactive console without os/exec's default NUL standard handles.
// Licenses are accepted by the user, never by the launcher.
func runSetupConsole(path string) error {
	root:=os.Getenv("SystemRoot")
	if root==""{return errors.New("SystemRoot tidak ditemukan")}
	exe:=filepath.Join(root,"System32","WindowsPowerShell","v1.0","powershell.exe")
	launcher,e:=os.Executable();if e!=nil{return e}
	args:=[]string{exe,"-NoLogo","-NoProfile","-ExecutionPolicy","RemoteSigned","-File",path,"-LauncherExe",launcher}
	for i,arg:=range args{args[i]=syscall.EscapeArg(arg)}
	app,e:=syscall.UTF16PtrFromString(exe);if e!=nil{return e}
	command,e:=syscall.UTF16FromString(strings.Join(args," "));if e!=nil{return e}
	dir,e:=syscall.UTF16PtrFromString(baseDir());if e!=nil{return e}
	si:=syscall.StartupInfo{Cb:uint32(unsafe.Sizeof(syscall.StartupInfo{}))}
	var pi syscall.ProcessInformation
	if e=syscall.CreateProcess(app,&command[0],nil,nil,false,0x10,nil,dir,&si,&pi);e!=nil{return e}
	defer syscall.CloseHandle(pi.Process)
	defer syscall.CloseHandle(pi.Thread)
	result,e:=syscall.WaitForSingleObject(pi.Process,0xffffffff)
	if e!=nil{return e};if result!=0{return fmt.Errorf("Setup console wait result: %d",result)}
	var code uint32
	if e=syscall.GetExitCodeProcess(pi.Process,&code);e!=nil{return e}
	if code!=0{return fmt.Errorf("Setup berhenti (exit %d); periksa Logs/setup-android.txt dan lisensi.",code)}
	return nil
}
func setupAndroid(c config) error {
	if running(){return errors.New("Tutup Android sebelum setup.")}
	// Script comes from this executable and is created locally. PSScriptRoot must be the app folder.
	f,e:=os.CreateTemp(baseDir(),"klikpro-setup-*.ps1")
	if e!=nil{return fmt.Errorf("Folder aplikasi tidak dapat ditulis: %w",e)}
	path:=f.Name()
	defer os.Remove(path)
	_,e=f.Write(embeddedSetup)
	closeErr:=f.Close()
	if e!=nil{return e};if closeErr!=nil{return closeErr}
	_ = os.Remove(local("Logs","setup-error.txt"))
	if e=runSetupConsole(path);e!=nil{
		if b,readErr:=os.ReadFile(local("Logs","setup-error.txt"));readErr==nil{
			detail:=strings.TrimSpace(strings.TrimPrefix(string(b),"\uFEFF"))
			if len(detail)>1600{detail=detail[:1600]}
			if detail!=""{return fmt.Errorf("%s\n%s",detail,e)}
		}
		return e
	}
	if !installed(){return errors.New("Setup selesai tetapi komponen wajib belum lengkap.")}
	report("Engine resmi dan Android 14 siap.")
	return nil
}
func dataFile(folder,ext string)(string,error){
	p:=local(folder);if e:=os.MkdirAll(p,0700);e!=nil{return "",e}
	return filepath.Join(p,time.Now().Format("20060102-150405.000")+ext),nil
}
func processImage(pid uint32) string {
	h,_,_:=k.NewProc("OpenProcess").Call(0x1000,0,uintptr(pid));if h==0{return ""}
	defer k.NewProc("CloseHandle").Call(h)
	buf:=make([]uint16,32768);size:=uint32(len(buf))
	r,_,_:=k.NewProc("QueryFullProcessImageNameW").Call(h,0,uintptr(unsafe.Pointer(&buf[0])),uintptr(unsafe.Pointer(&size)))
	if r==0{return ""};return syscall.UTF16ToString(buf[:size])
}
var enumMu sync.Mutex
var enumResult instance
var enumCallback = syscall.NewCallback(func(h,l uintptr) uintptr {
	if vis,_,_:=u.NewProc("IsWindowVisible").Call(h);vis==0{return 1}
	var pid uint32;u.NewProc("GetWindowThreadProcessId").Call(h,uintptr(unsafe.Pointer(&pid)))
	buf:=make([]uint16,512);u.NewProc("GetWindowTextW").Call(h,uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))
	title:=syscall.UTF16ToString(buf)
	if !strings.Contains(strings.ToLower(title),strings.ToLower(avdName)){return 1}
	p:=processImage(pid);rel,e:=filepath.Rel(filepath.Join(sdk(),"emulator"),p)
	if e!=nil||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator))||filepath.IsAbs(rel){return 1}
	name:=strings.ToLower(filepath.Base(p));if name!="emulator.exe"&&!strings.HasPrefix(name,"qemu-system-"){return 1}
	enumResult=instance{title:title,hwnd:uint64(h),pid:pid,running:true};return 0
})
func findWindow() instance {
	enumMu.Lock();defer enumMu.Unlock()
	enumResult=instance{}
	u.NewProc("EnumWindows").Call(enumCallback,0)
	return enumResult
}
