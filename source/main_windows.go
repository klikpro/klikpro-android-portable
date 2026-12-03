//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"
)

var (
	u=syscall.NewLazyDLL("user32.dll")
	k=syscall.NewLazyDLL("kernel32.dll")
	sh=syscall.NewLazyDLL("shell32.dll")
	dlg=syscall.NewLazyDLL("comdlg32.dll")
	hwnd,label uintptr
	cancelStartup context.CancelFunc
	logMu sync.Mutex
	finished bool
)
func w(s string)*uint16{p,_:=syscall.UTF16PtrFromString(strings.ReplaceAll(s,"\x00",""));return p}
func messageBox(s string,flags uintptr)uintptr{r,_,_:=u.NewProc("MessageBoxW").Call(hwnd,uintptr(unsafe.Pointer(w(s))),uintptr(unsafe.Pointer(w("Klikpro Android | LDPlayer Edition"))),flags);return r}
func logf(format string,a ...any){
	logMu.Lock();defer logMu.Unlock()
	_ = os.MkdirAll(local("Logs"),0700)
	f,e:=os.OpenFile(local("Logs","ldplayer-start.log"),os.O_CREATE|os.O_APPEND|os.O_WRONLY,0600);if e!=nil{return};defer f.Close()
	fmt.Fprintf(f,"%s  %s\r\n",time.Now().Format("2006-01-02 15:04:05"),fmt.Sprintf(format,a...))
}
func statusText(s string){
	logf("%s",s)
	if label!=0{u.NewProc("SetWindowTextW").Call(label,uintptr(unsafe.Pointer(w(s))))}
}
func openURL(s string){sh.NewProc("ShellExecuteW").Call(hwnd,uintptr(unsafe.Pointer(w("open"))),uintptr(unsafe.Pointer(w(s))),0,0,1)}
type openFile struct{
	Size uint32
	Owner,Instance,Filter,CustomFilter uintptr
	MaxCustomFilter,FilterIndex uint32
	File uintptr
	MaxFile uint32
	FileTitle uintptr
	MaxFileTitle uint32
	InitialDir,Title uintptr
	Flags uint32
	FileOffset,FileExtension uint16
	DefExt,CustomData,Hook,Template,Reserved uintptr
	Reserved2,FlagsEx uint32
}
func chooseConsole()(string,error){
	filter:=[]uint16{}
	for _,r:=range "LDPlayer Console (ldconsole.exe;dnconsole.exe)\x00ldconsole.exe;dnconsole.exe\x00\x00"{filter=append(filter,uint16(r))}
	buf:=make([]uint16,32768)
	o:=openFile{Size:uint32(unsafe.Sizeof(openFile{})),Owner:hwnd,Filter:uintptr(unsafe.Pointer(&filter[0])),File:uintptr(unsafe.Pointer(&buf[0])),MaxFile:uint32(len(buf)),FilterIndex:1,Flags:0x1000|0x800|0x80000|0x8}
	r,_,_:=dlg.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)));runtime.KeepAlive(filter);runtime.KeepAlive(buf)
	if r==0{return "",context.Canceled}
	p:=syscall.UTF16ToString(buf);if !validConsole(p){return "",errors.New("Pilih console dari instalasi resmi LDPlayer 9 yang lengkap.")}
	return p,nil
}
func windowPID(h uintptr)uint32{
	if h==0{return 0};if ok,_,_:=u.NewProc("IsWindow").Call(h);ok==0{return 0}
	var pid uint32;u.NewProc("GetWindowThreadProcessId").Call(h,uintptr(unsafe.Pointer(&pid)));return pid
}
type rect struct{L,T,R,B int32}
type monitorInfo struct{Size uint32;Monitor,Work rect;Flags uint32}
func fillsMonitor(h uintptr)bool{
	var r rect
	if ok,_,_:=u.NewProc("GetWindowRect").Call(h,uintptr(unsafe.Pointer(&r)));ok==0{return false}
	monitor,_,_:=u.NewProc("MonitorFromWindow").Call(h,2)
	mi:=monitorInfo{Size:uint32(unsafe.Sizeof(monitorInfo{}))}
	if ok,_,_:=u.NewProc("GetMonitorInfoW").Call(monitor,uintptr(unsafe.Pointer(&mi)));ok==0{return false}
	abs:=func(n int32)int32{if n<0{return -n};return n}
	return abs(r.L-mi.Monitor.L)<=8&&abs(r.T-mi.Monitor.T)<=8&&abs(r.R-mi.Monitor.R)<=8&&abs(r.B-mi.Monitor.B)<=8
}
func fullscreen(x instance)error{
	h:=uintptr(x.hwnd)
	if x.pid==0||windowPID(h)!=x.pid{return errors.New("Jendela Android tidak terverifikasi.")}
	if r,_,_:=u.NewProc("IsIconic").Call(h);r!=0{u.NewProc("ShowWindow").Call(h,9)}
	if fillsMonitor(h){u.NewProc("SetForegroundWindow").Call(h);return nil}
	u.NewProc("SetForegroundWindow").Call(h)
	time.Sleep(250*time.Millisecond)
	fg,_,_:=u.NewProc("GetForegroundWindow").Call()
	if fg!=h||windowPID(fg)!=x.pid{return errors.New("Windows tidak memberikan fokus. Klik Android lalu tekan F11.")}
	key:=u.NewProc("keybd_event");key.Call(0x7A,0,0,0);key.Call(0x7A,0,2,0)
	time.Sleep(time.Second)
	if fillsMonitor(h){return nil}
	fg,_,_=u.NewProc("GetForegroundWindow").Call()
	if windowPID(fg)==x.pid&&fillsMonitor(fg){return nil}
	return errors.New("Fullscreen belum terkonfirmasi. F11 mengaktifkan/menonaktifkan fullscreen resmi.")
}
func start(ctx context.Context)error{
	statusText("Mencari LDPlayer 9...")
	c:=loadConfig()
	if c.Console==""{
		p:=findConsole(ctx);var e error
		if p==""{p,e=setup(ctx);if e!=nil{return e}}
		if ctx.Err()!=nil{return ctx.Err()}
		if messageBox("Gunakan Android default (instance 0) dari instalasi ini?\r\n"+filepath.Dir(p)+"\r\n\r\nProfil Eco: 2 core, RAM virtual 2 GB, 720p. Pengaturan diterapkan saat instance berhenti. APK dan data tidak dihapus. FPS 30 dapat diatur melalui Settings resmi.",0x24|0x100)!=6{return context.Canceled}
		c=config{Console:p}
		if e=saveConfig(c);e!=nil{return e}
	}
	statusText("Memeriksa satu perangkat Android...")
	xs,e:=instances(ctx,c);if e!=nil{return e}
	p,e:=plan(xs,c.Configured);if e!=nil{return e}
	if p.apply{
		statusText("Menyiapkan profil ringan Eco...")
		if _,e=command(ctx,c,25*time.Second,ecoArgs()...);e!=nil{return e}
		c.Configured=true
		if e=saveConfig(c);e!=nil{return e}
	}
	if p.launch{
		statusText("Membuka LDPlayer...")
		if _,e=command(ctx,c,45*time.Second,"launch","--index","0");e!=nil{return e}
	}
	statusText("Menunggu Android siap...")
	x,e:=waitReady(ctx,c);if e!=nil{return e}
	statusText("Menyiapkan tampilan fullscreen...")
	if e=fullscreen(x);e!=nil{logf("Fullscreen: %s",e)}else{logf("Fullscreen verified.")}
	logf("Android siap. Launcher keluar; tidak ada polling atau service tambahan.")
	return nil
}
type wndClass struct{
	Size,Style uint32
	WndProc uintptr
	ClsExtra,WndExtra int32
	Instance,Icon,Cursor,Background,MenuName,ClassName,IconSm uintptr
}
type point struct{X,Y int32}
type msg struct{Hwnd uintptr;Message uint32;WParam,LParam uintptr;Time uint32;Pt point;Private uint32}
func wnd(h uintptr,m uint32,wp,lp uintptr)uintptr{
	switch m{
	case 0x10:
		if !finished&&cancelStartup!=nil{cancelStartup();u.NewProc("SetWindowTextW").Call(label,uintptr(unsafe.Pointer(w("Membatalkan startup..."))));return 0}
	case 0x8001:
		finished=true;u.NewProc("DestroyWindow").Call(h);return 0
	case 2:
		u.NewProc("PostQuitMessage").Call(0);return 0
	}
	r,_,_:=u.NewProc("DefWindowProcW").Call(h,uintptr(m),wp,lp);return r
}
func main(){
	if len(os.Args)==2&&os.Args[1]=="--verify-installer"{
		path,s,e:=fetchInstaller(context.Background(),func(s string){logf("%s",s)})
		if e!=nil{logf("Installer verification failed: %v",e);os.Exit(1)}
		logf("INSTALLER VERIFIED: %s",s.Subject);_ = os.RemoveAll(filepath.Dir(path));return
	}
	runtime.LockOSThread();defer runtime.UnlockOSThread()
	mutex,_,e:=k.NewProc("CreateMutexW").Call(0,0,uintptr(unsafe.Pointer(w("Local\\KlikproLDPlayerStartup"))))
	if mutex==0{messageBox("Tidak dapat membuka launcher.",0x30);return}
	defer k.NewProc("CloseHandle").Call(mutex)
	if e==syscall.Errno(183){messageBox("Klikpro sedang membuka Android.",0x40);return}
	u.NewProc("SetProcessDPIAware").Call()
	inst,_,_:=k.NewProc("GetModuleHandleW").Call(0)
	cursor,_,_:=u.NewProc("LoadCursorW").Call(0,32512)
	icon,_,_:=u.NewProc("LoadIconW").Call(0,32512)
	name:=w("KlikproLDPlayerStartupWindow")
	wc:=wndClass{Size:uint32(unsafe.Sizeof(wndClass{})),WndProc:syscall.NewCallback(wnd),Instance:inst,Cursor:cursor,Icon:icon,IconSm:icon,Background:16,ClassName:uintptr(unsafe.Pointer(name))}
	if ok,_,_:=u.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)));ok==0{messageBox("Gagal membuat jendela startup.",0x30);return}
	hwnd,_,_=u.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(name)),uintptr(unsafe.Pointer(w("Klikpro Android "+version))),0x00CA0000,0x80000000,0x80000000,530,158,0,0,inst,0)
	if hwnd==0{messageBox("Gagal membuat jendela startup.",0x30);return}
	label,_,_=u.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(w("STATIC"))),uintptr(unsafe.Pointer(w("Memulai Android..."))),0x50000000,20,20,480,80,hwnd,0,inst,0)
	u.NewProc("ShowWindow").Call(hwnd,5);u.NewProc("UpdateWindow").Call(hwnd)
	ctx,cancel:=context.WithCancel(context.Background());cancelStartup=cancel;defer cancel()
	go func(){
		if e:=start(ctx);e!=nil&&!errors.Is(e,context.Canceled){logf("PERHATIAN: %v",e);messageBox(e.Error()+"\r\n\r\nLog: "+local("Logs","ldplayer-start.log"),0x30)}
		u.NewProc("PostMessageW").Call(hwnd,0x8001,0,0)
	}()
	var m msg
	for{r,_,_:=u.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)),0,0,0);if int32(r)<=0{break};u.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)));u.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))}
	runtime.KeepAlive(name)
}
