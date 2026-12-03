//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	u                                                                = syscall.NewLazyDLL("user32.dll")
	k                                                                = syscall.NewLazyDLL("kernel32.dll")
	g                                                                = syscall.NewLazyDLL("gdi32.dll")
	sh                                                               = syscall.NewLazyDLL("shell32.dll")
	dlg                                                              = syscall.NewLazyDLL("comdlg32.dll")
	ps                                                               = syscall.NewLazyDLL("psapi.dll")
	create                                                           = u.NewProc("CreateWindowExW")
	def                                                              = u.NewProc("DefWindowProcW")
	post                                                             = u.NewProc("PostMessageW")
	send                                                             = u.NewProc("SendMessageW")
	show                                                             = u.NewProc("ShowWindow")
	settext                                                          = u.NewProc("SetWindowTextW")
	enable                                                           = u.NewProc("EnableWindow")
	message                                                          = u.NewProc("MessageBoxW")
	foreground                                                       = u.NewProc("GetForegroundWindow")
	setforeground                                                    = u.NewProc("SetForegroundWindow")
	hwnd, status, logbox, engineLabel, profileLabel, autoCheck, font uintptr
	buttons                                                          []uintptr
	cfg                                                              config
	busy, owned, exitAfterStop                                       bool
	jobs                                                             = make(chan func(), 128)
	logText                                                          string
)

const (
	wmDone       = 0x8001
	wmCommand    = 0x111
	wmClose      = 0x10
	wmDestroy    = 2
	wmDrop       = 0x233
	idEngine     = 101
	idSite       = 102
	idProfile    = 103
	idStart      = 104
	idStop       = 105
	idFullscreen = 106
	idAPK        = 107
	idStatus     = 108
	idShot       = 109
	idLog        = 110
	idBackup     = 111
	idRestore    = 112
	idFolder     = 113
	idAuto       = 114
	idHelp       = 115
)

func w(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(strings.ReplaceAll(s, "\x00", ""))
	return p
}
func txt(h uintptr, s string) { settext.Call(h, uintptr(unsafe.Pointer(w(s)))) }
func dlgMsg(s string, flags uintptr) uintptr {
	r, _, _ := message.Call(hwnd, uintptr(unsafe.Pointer(w(s))), uintptr(unsafe.Pointer(w("Klikpro Android Portable"))), flags)
	return r
}
func confirm(s string) bool { return dlgMsg(s, 0x24|0x100) == 6 }
func ui(f func())           { jobs <- f; post.Call(hwnd, wmDone, 0, 0) }
func log(s string) {
	line := time.Now().Format("15:04:05") + "  " + s
	logText += strings.ReplaceAll(strings.ReplaceAll(line, "\r\n", "\n"), "\n", "\r\n") + "\r\n"
	if len(logText) > 36000 {
		logText = logText[len(logText)-30000:]
		if i := strings.Index(logText, "\n"); i >= 0 {
			logText = logText[i+1:]
		}
	}
	txt(logbox, logText)
	send.Call(logbox, 0xB1, 0x7fffffff, 0x7fffffff)
	send.Call(logbox, 0xB7, 0, 0)
}
func work(label string, fn func(config) error) {
	if busy {
		return
	}
	busy = true
	for _, b := range buttons {
		enable.Call(b, 0)
	}
	txt(status, label+" ...")
	log(label)
	c := cfg
	go func() {
		err := fn(c)
		ui(func() {
			busy = false
			for _, b := range buttons {
				enable.Call(b, 1)
			}
			if err != nil {
				txt(status, "Perlu diperiksa")
				log("PERHATIAN: " + err.Error())
			} else {
				txt(status, "Selesai - lihat log")
				log("Selesai.")
			}
			if exitAfterStop {
				exitAfterStop = false
				if err == nil {
					u.NewProc("DestroyWindow").Call(hwnd)
				}
			}
		})
	}()
}
func report(s string) { ui(func() { log(s) }) }
func save() {
	if e := saveConfig(cfg); e != nil {
		log("Konfigurasi tidak dapat disimpan: " + e.Error())
	}
}
func refreshLabels() {
	if cfg.Console == "" {
		txt(engineLabel, "Engine: belum ditemukan - pilih ldconsole.exe")
	} else {
		txt(engineLabel, "Engine: "+cfg.Console)
	}
	p := profiles[cfg.Profile]
	txt(profileLabel, fmt.Sprintf("%s   |   %s core   |   RAM %s MB   |   %s", p.name, p.cpu, p.mem, strings.ReplaceAll(p.res, ",", " / ")))
	send.Call(autoCheck, 0xF1, 0, 0)
	if cfg.AutoFullscreen {
		send.Call(autoCheck, 0xF1, 1, 0)
	}
}
func openURL(s string) {
	sh.NewProc("ShellExecuteW").Call(hwnd, uintptr(unsafe.Pointer(w("open"))), uintptr(unsafe.Pointer(w(s))), 0, 0, 1)
}
func openFolder() { openURL(baseDir()) }
func selectedAPK(path string) {
	if path == "" {
		return
	}
	work("Instal / update APK", func(c config) error {
		pkg, e := apkInfo(path)
		if e != nil {
			return e
		}
		report(filepath.Base(path))
		out, e := adb(c, 180*time.Second, "install", "-r", path)
		if out != "" {
			report(out)
		}
		if e != nil {
			return e
		}
		if !adbSuccess(out) {
			return fmt.Errorf("Instalasi belum terkonfirmasi. Data aplikasi lama tidak dihapus.")
		}
		report("Instalasi terkonfirmasi oleh ADB (Success). Data lama dipertahankan jika kompatibel.")
		if pkg == "" {
			report("Package tidak terbaca; buka aplikasi dari Android.")
			return nil
		}
		report("Package: " + pkg)
		out, e = checkedCLI(c, 20*time.Second, "runapp", "--index", idx, "--packagename", pkg)
		if out != "" {
			report(out)
		}
		if e != nil {
			return fmt.Errorf("APK terinstal, tetapi buka aplikasi gagal: %w", e)
		}
		report("Perintah buka aplikasi dikirim; periksa tampilan Android.")
		return nil
	})
}
func fullscreen(x instance) error {
	h := uintptr(x.hwnd)
	if h == 0 {
		return fmt.Errorf("Jendela emulator belum tersedia")
	}
	r, _, _ := u.NewProc("IsWindow").Call(h)
	if r == 0 {
		return fmt.Errorf("Jendela emulator tidak valid")
	}
	var pid uint32
	u.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	if x.pid == 0 || pid != x.pid {
		return fmt.Errorf("Pemilik jendela belum terverifikasi; tekan F11 langsung di LDPlayer")
	}
	if fillsMonitor(h) {
		show.Call(h, 5)
		return nil
	}
	if r, _, _ := u.NewProc("IsIconic").Call(h); r != 0 {
		show.Call(h, 9)
	}
	setforeground.Call(h)
	time.Sleep(200 * time.Millisecond)
	r, _, _ = foreground.Call()
	if r != h {
		return fmt.Errorf("Windows tidak memberi fokus ke LDPlayer. Klik jendela Android lalu tekan F11")
	}
	key := u.NewProc("keybd_event")
	key.Call(0x7A, 0, 0, 0)
	key.Call(0x7A, 0, 2, 0)
	time.Sleep(700 * time.Millisecond)
	if !fillsMonitor(h) {
		return fmt.Errorf("Fullscreen otomatis belum terverifikasi. Tekan F11 langsung di Android bila belum fullscreen")
	}
	return nil
}

type rect struct{ L, T, R, B int32 }
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

func fillsMonitor(h uintptr) bool {
	var r rect
	ok, _, _ := u.NewProc("GetWindowRect").Call(h, uintptr(unsafe.Pointer(&r)))
	if ok == 0 {
		return false
	}
	m, _, _ := u.NewProc("MonitorFromWindow").Call(h, 2)
	mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
	ok, _, _ = u.NewProc("GetMonitorInfoW").Call(m, uintptr(unsafe.Pointer(&mi)))
	if ok == 0 {
		return false
	}
	abs := func(a int32) int32 {
		if a < 0 {
			return -a
		}
		return a
	}
	return abs(r.L-mi.Monitor.L) <= 8 && abs(r.T-mi.Monitor.T) <= 8 && abs(r.R-mi.Monitor.R) <= 8 && abs(r.B-mi.Monitor.B) <= 8
}
func start() {
	work("Jalankan Android", func(c config) error {
		xs, e := list(c)
		if e != nil {
			return e
		}
		x, e := target(xs)
		if e != nil {
			return e
		}
		if otherActive(xs) {
			return fmt.Errorf("Instance LDPlayer lain aktif. Tutup sendiri sebelum memakai mode single Android; tidak ada instance lain yang diubah.")
		}
		if !active(x) {
			p := profiles[c.Profile]
			out, e := checkedCLI(c, 25*time.Second, p.args()...)
			if out != "" {
				report(out)
			}
			if e != nil {
				return e
			}
			report("Profil " + p.name + " dikirim. Atur FPS 30 dan Low Resources di Settings LDPlayer.")
			ui(func() { owned = true })
			out, e = checkedCLI(c, 30*time.Second, "launch", "--index", idx)
			if out != "" {
				report(out)
			}
			if e != nil {
				return e
			}
		} else {
			report("Instance 0 sudah aktif; konfigurasi tidak diubah saat berjalan.")
		}
		x, e = waitState(c, true, 120*time.Second)
		if e != nil {
			return e
		}
		report("Android berjalan (instance 0). ADB bisa memerlukan waktu boot tambahan.")
		if c.AutoFullscreen {
			if e = fullscreen(x); e != nil {
				report(e.Error())
			} else {
				report("Jendela memenuhi monitor. Alt+Tab untuk kembali ke launcher.")
			}
		}
		return nil
	})
}
func stopEngine(c config) error {
	x, e := current(c)
	if e != nil {
		return e
	}
	if !active(x) {
		ui(func() { owned = false })
		report("Instance 0 sudah berhenti.")
		return nil
	}
	s, e := checkedCLI(c, 30*time.Second, "quit", "--index", idx)
	if s != "" {
		report(s)
	}
	if e != nil {
		return e
	}
	_, e = waitState(c, false, 45*time.Second)
	if e != nil {
		return e
	}
	ui(func() { owned = false })
	report("Instance 0 berhenti; instance lain tidak disentuh.")
	return nil
}
func statusCheck() {
	work("Cek engine & resource", func(c config) error {
		x, e := current(c)
		if e != nil {
			return e
		}
		report(fmt.Sprintf("Instance 0: %s | running=%v | PID=%d | VM PID=%d", x.title, x.running, x.pid, x.vmPID))
		if x.running {
			if s, e := resource(x); e == nil {
				report(s)
			} else {
				report(e.Error())
			}
			if s, e := adb(c, 15*time.Second, "shell", "getprop", "ro.build.version.release"); e == nil {
				report("Android: " + s)
			} else {
				report(e.Error())
			}
		}
		return nil
	})
}
func screenshot() {
	work("Screenshot Android", func(c config) error {
		p, e := adbReady(c)
		if e != nil {
			return e
		}
		b, s, e := runRaw(p, 30*time.Second, "-s", "127.0.0.1:5555", "exec-out", "screencap", "-p")
		if e != nil {
			return fmt.Errorf("%w: %s", e, s)
		}
		if len(b) < 8 || string(b[:8]) != "\x89PNG\r\n\x1a\n" {
			return fmt.Errorf("Screenshot PNG tidak valid")
		}
		f, e := dataFile("Screenshots", ".png")
		if e != nil {
			return e
		}
		if e = os.WriteFile(f, b, 0600); e != nil {
			return e
		}
		report("Tersimpan: " + f)
		return nil
	})
}
func logs() {
	work("Ekspor Logcat", func(c config) error {
		out, e := adb(c, 30*time.Second, "logcat", "-d", "-t", "500", "-v", "threadtime")
		if e != nil {
			return e
		}
		crash, e2 := adb(c, 20*time.Second, "logcat", "-b", "crash", "-d", "-t", "100", "-v", "threadtime")
		if e2 != nil {
			crash = "Buffer crash tidak tersedia: " + e2.Error()
		}
		f, e := dataFile("Logs", ".txt")
		if e != nil {
			return e
		}
		if e = os.WriteFile(f, []byte(out+"\n\n--- CRASH BUFFER ---\n"+crash+"\n"), 0600); e != nil {
			return e
		}
		report("Log tersimpan: " + f + " (snapshot, bukan live)")
		return nil
	})
}
func backup() {
	work("Backup Android", func(c config) error {
		x, e := current(c)
		if e != nil {
			return e
		}
		if active(x) {
			return fmt.Errorf("Hentikan Android sebelum backup untuk konsistensi data")
		}
		f, e := dataFile("Backup", ".ldbk")
		if e != nil {
			return e
		}
		s, e := checkedCLI(c, 20*time.Minute, "backup", "--index", idx, "--file", f)
		if s != "" {
			report(s)
		}
		if e != nil {
			return e
		}
		fi, e := os.Stat(f)
		if e != nil || fi.Size() == 0 {
			return fmt.Errorf("File backup belum terkonfirmasi")
		}
		report(fmt.Sprintf("Backup: %s (%d byte). Gunakan versi engine yang sesuai saat restore.", f, fi.Size()))
		return nil
	})
}
func restore() {
	f := fileDialog("Backup LDPlayer (*.ldbk)\x00*.ldbk\x00\x00")
	if f == "" || !confirm("Restore akan mengganti data Android instance 0. Pastikan backup data saat ini tersedia. Lanjutkan?") {
		return
	}
	work("Restore Android", func(c config) error {
		x, e := current(c)
		if e != nil {
			return e
		}
		if active(x) {
			return fmt.Errorf("Hentikan Android sebelum restore")
		}
		if !strings.EqualFold(filepath.Ext(f), ".ldbk") {
			return fmt.Errorf("File harus .ldbk")
		}
		s, e := checkedCLI(c, 20*time.Minute, "restore", "--index", idx, "--file", f)
		if s != "" {
			report(s)
		}
		if e != nil {
			return e
		}
		report("Perintah restore selesai; verifikasi data dengan menjalankan Android.")
		return nil
	})
}

type ft struct{ lo, hi uint32 }

func (f ft) ticks() uint64 { return uint64(f.hi)<<32 | uint64(f.lo) }

type memCounters struct {
	cb, fault                                                           uint32
	peakWS, ws, peakPaged, paged, peakNon, non, page, peakPage, private uintptr
}

func sample(pid uint32) (uint64, uintptr, bool) {
	h, _, _ := k.NewProc("OpenProcess").Call(0x400|0x10, 0, uintptr(pid))
	if h == 0 {
		return 0, 0, false
	}
	defer k.NewProc("CloseHandle").Call(h)
	var a, b, c, d ft
	m := memCounters{cb: uint32(unsafe.Sizeof(memCounters{}))}
	r, _, _ := k.NewProc("GetProcessTimes").Call(h, uintptr(unsafe.Pointer(&a)), uintptr(unsafe.Pointer(&b)), uintptr(unsafe.Pointer(&c)), uintptr(unsafe.Pointer(&d)))
	s, _, _ := ps.NewProc("GetProcessMemoryInfo").Call(h, uintptr(unsafe.Pointer(&m)), uintptr(m.cb))
	return c.ticks() + d.ticks(), m.ws, r != 0 && s != 0
}
func resource(x instance) (string, error) {
	pids := []uint32{x.pid}
	if x.vmPID != x.pid {
		pids = append(pids, x.vmPID)
	}
	first := map[uint32]uint64{}
	t := time.Now()
	for _, p := range pids {
		if p > 0 {
			a, _, ok := sample(p)
			if ok {
				first[p] = a
			}
		}
	}
	time.Sleep(time.Second)
	var ticks uint64
	var mem uintptr
	count := 0
	for p, a := range first {
		b, m, ok := sample(p)
		if ok && b >= a {
			ticks += b - a
			mem += m
			count++
		}
	}
	if count == 0 {
		return "", fmt.Errorf("Akses resource PID ditolak atau proses selesai")
	}
	cpu := float64(ticks) / 1e7 / time.Since(t).Seconds() / float64(runtime.NumCPU()) * 100
	return fmt.Sprintf("CPU %.1f%% | RAM working set %.0f MB | %d/%d PID terbaca (bukan seluruh service)", cpu, float64(mem)/1048576, count, len(pids)), nil
}

type openFile struct {
	Size                                         uint32
	Owner, Instance, Filter, CustomFilter        uintptr
	MaxCustomFilter, FilterIndex                 uint32
	File                                         uintptr
	MaxFile                                      uint32
	FileTitle                                    uintptr
	MaxFileTitle                                 uint32
	InitialDir, Title                            uintptr
	Flags                                        uint32
	FileOffset, FileExtension                    uint16
	DefExt, CustomData, Hook, Template, Reserved uintptr
	Reserved2, FlagsEx                           uint32
}

func fileDialog(filter string) string {
	f := make([]uint16, 0, len(filter))
	for _, r := range filter {
		f = append(f, uint16(r))
	}
	buf := make([]uint16, 32768)
	o := openFile{Size: uint32(unsafe.Sizeof(openFile{})), Owner: hwnd, Filter: uintptr(unsafe.Pointer(&f[0])), File: uintptr(unsafe.Pointer(&buf[0])), MaxFile: uint32(len(buf)), FilterIndex: 1, Flags: 0x1000 | 0x800 | 0x80000 | 0x8}
	r, _, _ := dlg.NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(f)
	runtime.KeepAlive(buf)
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}
func dropFile(h uintptr) {
	defer sh.NewProc("DragFinish").Call(h)
	q := sh.NewProc("DragQueryFileW")
	n, _, _ := q.Call(h, 0xffffffff, 0, 0)
	if busy || n != 1 {
		log("Tarik tepat satu APK ketika launcher tidak sibuk.")
		return
	}
	l, _, _ := q.Call(h, 0, 0, 0)
	if l == 0 || l > 32767 {
		return
	}
	b := make([]uint16, l+1)
	q.Call(h, 0, uintptr(unsafe.Pointer(&b[0])), l+1)
	selectedAPK(syscall.UTF16ToString(b))
}
func closeLauncher() {
	if busy {
		dlgMsg("Operasi masih berlangsung. Jangan tutup launcher ketika proses engine belum selesai.", 0x30)
		return
	}
	if !owned {
		u.NewProc("DestroyWindow").Call(hwnd)
		return
	}
	if !confirm("Hentikan Android yang dijalankan melalui launcher ini, lalu keluar? Pilih No untuk tetap membuka launcher.") {
		return
	}
	exitAfterStop = true
	work("Hentikan Android sebelum keluar", func(c config) error {
		if e := stopEngine(c); e != nil {
			return e
		}
		ui(func() { owned = false })
		return nil
	})
}
func click(id int) {
	if busy {
		return
	}
	switch id {
	case idEngine:
		p := fileDialog("LDPlayer console (ldconsole.exe;dnconsole.exe)\x00ldconsole.exe;dnconsole.exe\x00\x00")
		if p != "" {
			if !isConsole(p) {
				dlgMsg("Pilih ldconsole.exe atau dnconsole.exe resmi.", 0x30)
				return
			}
			if owned {
				dlgMsg("Hentikan Android yang sedang dikelola sebelum mengganti engine.", 0x30)
				return
			}
			cfg.Console = p
			save()
			refreshLabels()
			statusCheck()
		}
	case idSite:
		openURL("https://www.ldplayer.net/")
	case idProfile:
		cfg.Profile = (cfg.Profile + 1) % len(profiles)
		save()
		refreshLabels()
		log("Profil berlaku pada start berikutnya setelah Android berhenti.")
	case idStart:
		start()
	case idStop:
		if confirm("Hentikan instance LDPlayer 0? Data aplikasi tetap tersimpan.") {
			work("Hentikan Android", stopEngine)
		}
	case idFullscreen:
		work("Fullscreen Android", func(c config) error {
			x, e := ready(c)
			if e != nil {
				return e
			}
			return fullscreen(x)
		})
	case idAPK:
		selectedAPK(fileDialog("Android APK (*.apk)\x00*.apk\x00\x00"))
	case idStatus:
		statusCheck()
	case idShot:
		screenshot()
	case idLog:
		logs()
	case idBackup:
		backup()
	case idRestore:
		restore()
	case idFolder:
		openFolder()
	case idAuto:
		cfg.AutoFullscreen = !cfg.AutoFullscreen
		save()
		refreshLabels()
	case idHelp:
		dlgMsg("1. Instal LDPlayer resmi (14 atau 9), pilih ldconsole.exe.\r\n2. Aktifkan ADB lokal di Settings, Low Resources, dan set 30 FPS.\r\n3. Pilih Eco, lalu Jalankan Android. F11 untuk fullscreen; Alt+Tab kembali.\r\n4. Tarik satu APK ke launcher atau klik Instal APK.\r\n5. Cek resource, screenshot, ekspor Logcat bila diperlukan.\r\n6. Hentikan sebelum backup/restore.\r\n\r\nLauncher mengelola instance 0 saja. Engine dan data LDPlayer tetap di lokasi resminya kecuali dipasang sendiri pada folder Engine. Driver Windows tidak dibundel.", 0x40)
	}
}

type wndClass struct {
	Size, Style                                                     uint32
	WndProc                                                         uintptr
	ClsExtra, WndExtra                                              int32
	Instance, Icon, Cursor, Background, MenuName, ClassName, IconSm uintptr
}
type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}

func child(class, text string, style uint32, x, y, width, height, id int) uintptr {
	h, _, _ := create.Call(0, uintptr(unsafe.Pointer(w(class))), uintptr(unsafe.Pointer(w(text))), uintptr(style|0x50000000), uintptr(x), uintptr(y), uintptr(width), uintptr(height), hwnd, uintptr(id), 0, 0)
	if h != 0 {
		send.Call(h, 0x30, font, 1)
	}
	return h
}
func button(label string, x, y, width, id int) uintptr {
	h := child("BUTTON", label, 0x10000, x, y, width, 34, id)
	buttons = append(buttons, h)
	return h
}
func layout() {
	font, _, _ = g.NewProc("CreateFontW").Call(uintptr(^uint32(17-1)), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(w("Segoe UI"))))
	child("STATIC", "KLIKPRO ANDROID PORTABLE  |  v"+version, 0, 20, 16, 740, 30, 0)
	child("STATIC", "Single Android  •  APK Testing  •  Low resource", 0, 20, 48, 740, 24, 0)
	engineLabel = child("STATIC", "", 0, 20, 84, 740, 42, 0)
	button("Pilih engine", 20, 126, 174, idEngine)
	button("Unduh LDPlayer resmi", 204, 126, 174, idSite)
	button("Cek status / resource", 388, 126, 174, idStatus)
	button("Panduan", 572, 126, 174, idHelp)
	profileLabel = child("STATIC", "", 0, 20, 178, 740, 24, 0)
	button("Ganti profil Eco / Balanced", 20, 208, 254, idProfile)
	autoCheck = child("BUTTON", "Fullscreen otomatis", 0x10003, 290, 208, 220, 34, idAuto)
	buttons = append(buttons, autoCheck)
	child("STATIC", "Set FPS 30 dan Low Resources di LDPlayer Settings.", 0, 20, 250, 740, 24, 0)
	button("Jalankan Android", 20, 284, 174, idStart)
	button("Hentikan Android", 204, 284, 174, idStop)
	button("Fullscreen", 388, 284, 174, idFullscreen)
	button("Instal / update APK", 572, 284, 174, idAPK)
	button("Screenshot", 20, 328, 174, idShot)
	button("Ekspor Logcat", 204, 328, 174, idLog)
	button("Backup Android", 388, 328, 174, idBackup)
	button("Restore Android", 572, 328, 174, idRestore)
	status = child("STATIC", "Siap", 0, 20, 380, 560, 26, 0)
	button("Buka folder", 572, 370, 174, idFolder)
	logbox = child("EDIT", "", 0x800000|0x200000|0x4|0x800|0x40, 20, 412, 726, 150, 0)
	child("STATIC", "Tarik satu file APK ke launcher  |  F11: fullscreen  |  Alt+Tab: kembali", 0, 20, 572, 740, 25, 0)
	sh.NewProc("DragAcceptFiles").Call(hwnd, 1)
	sh.NewProc("DragAcceptFiles").Call(logbox, 0)
	refreshLabels()
	log("Launcher siap. Tidak ada proses pemantau yang berjalan terus-menerus.")
	if cfg.Console == "" {
		log("LDPlayer belum ditemukan. Gunakan tombol Unduh atau Pilih engine.")
	} else {
		log("Engine ditemukan. Klik Cek status atau Jalankan Android.")
	}
}
func wnd(h uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case wmCommand:
		click(int(wp & 0xffff))
		return 0
	case wmDone:
		for {
			select {
			case f := <-jobs:
				f()
			default:
				return 0
			}
		}
	case wmDrop:
		dropFile(wp)
		return 0
	case wmClose:
		closeLauncher()
		return 0
	case wmDestroy:
		u.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := def.Call(h, uintptr(m), wp, lp)
	return r
}
func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u.NewProc("SetProcessDPIAware").Call()
	cfg = loadConfig()
	hinst, _, _ := k.NewProc("GetModuleHandleW").Call(0)
	cursor, _, _ := u.NewProc("LoadCursorW").Call(0, 32512)
	icon, _, _ := u.NewProc("LoadIconW").Call(0, 32512)
	className, _ := syscall.UTF16PtrFromString("KlikproAndroidPortableWindow")
	wc := wndClass{Size: uint32(unsafe.Sizeof(wndClass{})), WndProc: syscall.NewCallback(wnd), Instance: hinst, Cursor: cursor, Icon: icon, IconSm: icon, Background: 16, ClassName: uintptr(unsafe.Pointer(className))}
	a, _, _ := u.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	if a == 0 {
		dlgMsg("Tidak dapat mendaftarkan window class.", 0x10)
		return
	}
	hwnd, _, _ = create.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(w("Klikpro Android Portable v"+version))), 0x00CA0000, 0x80000000, 0x80000000, 786, 646, 0, 0, hinst, 0)
	if hwnd == 0 {
		dlgMsg("Tidak dapat membuat jendela launcher.", 0x10)
		return
	}
	layout()
	show.Call(hwnd, 5)
	u.NewProc("UpdateWindow").Call(hwnd)
	var m msg
	for {
		r, _, _ := u.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		u.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
	runtime.KeepAlive(className)
}
