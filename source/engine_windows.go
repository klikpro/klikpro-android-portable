//go:build windows

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

type config struct {
	Console string `json:"console"`
	Configured bool `json:"configured"`
}

func baseDir()string{p,e:=os.Executable();if e!=nil{return "."};return filepath.Dir(p)}
func local(p ...string)string{return filepath.Join(append([]string{baseDir()},p...)...)}
func isFile(p string)bool{s,e:=os.Stat(p);return e==nil&&s.Mode().IsRegular()&&s.Size()>0}
func consoleAt(dir string)string{
	if !isFile(filepath.Join(dir,"dnplayer.exe"))&&!isFile(filepath.Join(dir,"ldplayer.exe")){return ""}
	for _,n:=range []string{"ldconsole.exe","dnconsole.exe"}{p:=filepath.Join(dir,n);if isFile(p){return p}}
	return ""
}
func validConsole(p string)bool{
	n:=strings.ToLower(filepath.Base(p));return (n=="ldconsole.exe"||n=="dnconsole.exe")&&isFile(p)&&consoleAt(filepath.Dir(p))!=""
}
func loadConfig()config{
	var c config
	if b,e:=os.ReadFile(local("ldplayer-config.json"));e==nil{_ = json.Unmarshal(b,&c)}
	if c.Console!=""&&!filepath.IsAbs(c.Console){c.Console=local(c.Console)}
	if !validConsole(c.Console){c=config{}}
	return c
}
func saveConfig(c config)error{
	if r,e:=filepath.Rel(baseDir(),c.Console);e==nil&&r!=".."&&!strings.HasPrefix(r,".."+string(os.PathSeparator)){c.Console=r}
	b,e:=json.MarshalIndent(c,"","  ");if e!=nil{return e}
	tmp:=local("ldplayer-config.json.tmp")
	if e=os.WriteFile(tmp,b,0600);e!=nil{return e}
	return os.Rename(tmp,local("ldplayer-config.json"))
}
func run(ctx context.Context,exe string,limit time.Duration,env []string,args ...string)(string,error){
	c,cancel:=context.WithTimeout(ctx,limit);defer cancel()
	cmd:=exec.CommandContext(c,exe,args...);cmd.Dir=filepath.Dir(exe);cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true,CreationFlags:0x08000000};cmd.WaitDelay=2*time.Second
	if env!=nil{cmd.Env=env}
	b,e:=cmd.CombinedOutput()
	if c.Err()!=nil{e=c.Err()}
	return strings.TrimSpace(string(b)),e
}
func powershell()string{return filepath.Join(os.Getenv("SystemRoot"),"System32","WindowsPowerShell","v1.0","powershell.exe")}
func registryLocations(ctx context.Context)[]string{
	s:=`$ErrorActionPreference='SilentlyContinue'; $roots=@('HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*','HKLM:\SOFTWARE\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\*','HKCU:\SOFTWARE\Microsoft\Windows\CurrentVersion\Uninstall\*'); Get-ItemProperty $roots | Where-Object {$_.DisplayName -match '(?i)LDPlayer\s*9' -or ($_.DisplayName -match '(?i)LDPlayer' -and $_.InstallLocation -match '(?i)LDPlayer9')} | ForEach-Object { if($_.InstallLocation){$_.InstallLocation}; if($_.DisplayIcon){$v=$_.DisplayIcon -replace ',\s*-?\d+$','';$v=$v.Trim('"');if($v -match '\.exe$'){Split-Path -Parent $v}} }`
	out,e:=run(ctx,powershell(),12*time.Second,nil,"-NoProfile","-NonInteractive","-Command",s)
	if e!=nil{return nil}
	var result []string
	for _,l:=range strings.Split(strings.ReplaceAll(out,"\r",""),"\n"){p:=strings.TrimSpace(l);if filepath.IsAbs(p){result=append(result,p)}}
	return result
}
func findConsole(ctx context.Context)string{
	roots:=[]string{local("Engine","LDPlayer9"),local("Engine","LDPlayer9","LDPlayer9"),local("Engine","LDPlayer9","LDPlayer","LDPlayer9"),local("Engine","LDPlayer"),local("LDPlayer9"),baseDir()}
	for _,drive:=range []string{os.Getenv("SystemDrive")+`\`,`C:\`,`D:\`,`E:\`,`F:\`}{
		if !filepath.IsAbs(drive){continue}
		for _,dir:=range []string{`LDPlayer\LDPlayer9`,`LDPlayer9`,`leidian\LDPlayer9`,`Program Files\LDPlayer\LDPlayer9`,`Program Files (x86)\LDPlayer\LDPlayer9`}{roots=append(roots,filepath.Join(drive,dir))}
	}
	for _,dir:=range roots{if p:=consoleAt(dir);p!=""{return p}}
	for _,dir:=range registryLocations(ctx){if p:=consoleAt(dir);p!=""{return p}}
	return ""
}
func command(ctx context.Context,c config,limit time.Duration,args ...string)(string,error){
	if !validConsole(c.Console){return "",errors.New("File console LDPlayer tidak ditemukan.")}
	out,e:=run(ctx,c.Console,limit,nil,args...)
	logf("CLI %s: %s",strings.Join(args," "),out)
	return out,formatResult(out,e)
}
func instances(ctx context.Context,c config)([]instance,error){
	out,e:=command(ctx,c,12*time.Second,"list2");if e!=nil{return nil,e}
	xs:=parseList(out);if len(xs)==0{return nil,errors.New("LDPlayer tidak mengembalikan daftar instance valid. Periksa instalasi/driver resmi.")}
	return xs,nil
}
func waitReady(ctx context.Context,c config)(instance,error){
	deadline:=time.Now().Add(150*time.Second)
	for time.Now().Before(deadline){
		if ctx.Err()!=nil{return instance{},ctx.Err()}
		xs,e:=instances(ctx,c)
		if e==nil{if x,e:=target(xs);e==nil&&x.running&&x.hwnd!=0&&x.pid!=0&&windowPID(uintptr(x.hwnd))==x.pid{return x,nil}}
		select{case <-ctx.Done():return instance{},ctx.Err();case <-time.After(1500*time.Millisecond):}
	}
	return instance{},errors.New("Android belum terkonfirmasi berjalan. Periksa jendela LDPlayer, VT dan driver resmi; tidak ada instance lain yang dihentikan.")
}
func officialHost(u *url.URL)bool{
	h:=strings.ToLower(u.Hostname())
	return u.Scheme=="https"&&(h=="ldplayer.net"||strings.HasSuffix(h,".ldplayer.net")||h=="ldrescdn.com"||strings.HasSuffix(h,".ldrescdn.com"))
}
func downloadInstaller(ctx context.Context,path string,progress func(string))error{
	client:=&http.Client{Timeout:25*time.Minute,CheckRedirect:func(req *http.Request,via []*http.Request)error{
		if len(via)>=8||!officialHost(req.URL){return errors.New("redirect outside official LDPlayer HTTPS domains")};return nil
	}}
	req,e:=http.NewRequestWithContext(ctx,http.MethodGet,installerURL,nil);if e!=nil{return e}
	if !officialHost(req.URL){return errors.New("invalid official URL")}
	req.Header.Set("User-Agent","KlikproAndroid/0.3 (Windows)")
	resp,e:=client.Do(req);if e!=nil{return e};defer resp.Body.Close()
	if resp.StatusCode!=http.StatusOK{return fmt.Errorf("official installer HTTP %d",resp.StatusCode)}
	const max int64=3<<30
	if resp.ContentLength>max{return errors.New("installer larger than supported size")}
	f,e:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{return e}
	defer f.Close()
	buf:=make([]byte,128<<10);var count int64;last:=time.Time{}
	for{
		n,readErr:=resp.Body.Read(buf);if n>0{
			count+=int64(n);if count>max{return errors.New("installer exceeds size limit")}
			if _,e=f.Write(buf[:n]);e!=nil{return e}
			if time.Since(last)>time.Second{progress(fmt.Sprintf("Mengunduh installer LDPlayer resmi: %.1f MB",float64(count)/1048576));last=time.Now()}
		}
		if readErr==io.EOF{break};if readErr!=nil{return readErr}
	}
	if count<1024||(resp.ContentLength>=0&&count!=resp.ContentLength){return errors.New("installer incomplete")}
	return f.Close()
}
type signature struct{Status,Subject string}
func verifyInstaller(ctx context.Context,path string)(signature,error){
	env:=append(os.Environ(),"KLIKPRO_INSTALLER="+path)
	s:=`$ErrorActionPreference='Stop';$s=Get-AuthenticodeSignature -LiteralPath $env:KLIKPRO_INSTALLER;[pscustomobject]@{Status=[string]$s.Status;Subject=[string]$s.SignerCertificate.Subject}|ConvertTo-Json -Compress`
	out,e:=run(ctx,powershell(),90*time.Second,env,"-NoProfile","-NonInteractive","-Command",s)
	if e!=nil{return signature{},fmt.Errorf("signature verification: %w (%s)",e,out)}
	var v signature
	if e=json.Unmarshal([]byte(out),&v);e!=nil{return v,e}
	if !strings.EqualFold(v.Status,"Valid")||strings.TrimSpace(v.Subject)==""{return v,fmt.Errorf("installer signature not valid: %s",v.Status)}
	logf("Authenticode Valid: %s",v.Subject)
	return v,nil
}
func fetchInstaller(ctx context.Context,progress func(string))(string,signature,error){
	dir,e:=os.MkdirTemp("","KlikproLD9-");if e!=nil{return "",signature{},e}
	path:=filepath.Join(dir,"LDPlayer9.exe")
	if e=downloadInstaller(ctx,path,progress);e!=nil{_ = os.RemoveAll(dir);return "",signature{},e}
	progress("Memeriksa tanda tangan digital installer...")
	v,e:=verifyInstaller(ctx,path)
	if e!=nil{_ = os.RemoveAll(dir);return "",v,e}
	return path,v,nil
}
type shellInfo struct{
	Size,Mask uint32
	Owner,Verb,File,Parameters,Directory uintptr
	Show int32
	Instance,IDList,Class,ClassKey uintptr
	HotKey uint32
	Icon,Process uintptr
}
func runInstaller(ctx context.Context,path string)error{
	verb,file,dir:=w("open"),w(path),w(filepath.Dir(path))
	info:=shellInfo{Size:uint32(unsafe.Sizeof(shellInfo{})),Mask:0x40|0x100,Owner:hwnd,Verb:uintptr(unsafe.Pointer(verb)),File:uintptr(unsafe.Pointer(file)),Directory:uintptr(unsafe.Pointer(dir)),Show:1}
	r,_,e:=sh.NewProc("ShellExecuteExW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(verb);runtime.KeepAlive(file);runtime.KeepAlive(dir)
	if r==0{return fmt.Errorf("installer tidak dapat dibuka: %v",e)}
	if info.Process==0{return errors.New("Installer dibuka tetapi prosesnya tidak dapat dipantau. Selesaikan instalasi lalu klik KlikproAndroid.exe lagi.")}
	defer syscall.CloseHandle(syscall.Handle(info.Process))
	deadline:=time.Now().Add(45*time.Minute)
	for time.Now().Before(deadline){
		if ctx.Err()!=nil{return ctx.Err()}
		code,e:=syscall.WaitForSingleObject(syscall.Handle(info.Process),500)
		if e!=nil{return e};if code==0{return nil}
	}
	return errors.New("Installer masih berjalan. Selesaikan instalasi resmi lalu klik EXE lagi; proses installer tidak dipaksa berhenti.")
}
func setup(ctx context.Context)(string,error){
	choice:=messageBox("LDPlayer 9 belum ditemukan.\r\n\r\nYa: unduh dan buka installer resmi (persetujuan lisensi dan UAC tetap di installer).\r\nTidak: pilih ldconsole.exe dari LDPlayer 9 yang sudah Anda miliki.\r\nBatal: keluar.",0x23|0x100)
	switch choice{case 7:return chooseConsole();case 6:default:return "",context.Canceled}
	path,signature,e:=fetchInstaller(ctx,statusText)
	if e!=nil{
		messageBox("Unduhan/verifikasi otomatis gagal. Installer tidak dijalankan.\r\n"+e.Error()+"\r\n\r\nSitus resmi akan dibuka; setelah memasang LDPlayer 9, jalankan Klikpro lagi.",0x30)
		openURL("https://www.ldplayer.net/versions")
		return "",e
	}
	dir:=local("Engine","LDPlayer9")
	if e=os.MkdirAll(dir,0755);e!=nil{return "",e}
	if messageBox("Installer resmi bertanda tangan valid:\r\n"+signature.Subject+"\r\n\r\nUntuk penyimpanan lokal, pilih Custom Install dan lokasi:\r\n"+dir+"\r\n\r\nAnda boleh memakai lokasi standar. Tinjau lisensi dan opsi installer sendiri.\r\n\r\nBuka installer sekarang?",0x24|0x100)!=6{
		_ = os.RemoveAll(filepath.Dir(path));return "",context.Canceled
	}
	statusText("Selesaikan instalasi resmi LDPlayer...")
	if e=runInstaller(ctx,path);e!=nil{return "",e}
	statusText("Mencari engine yang baru dipasang...")
	for i:=0;i<5;i++{
		if p:=findConsole(ctx);p!=""{_ = os.RemoveAll(filepath.Dir(path));return p,nil}
		select{case <-ctx.Done():return "",ctx.Err();case <-time.After(2*time.Second):}
	}
	messageBox("Lokasi LDPlayer 9 belum ditemukan otomatis. Pilih ldconsole.exe/dnconsole.exe dari folder instalasi setelah proses installer selesai.",0x40)
	return chooseConsole()
}
