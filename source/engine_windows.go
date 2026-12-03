//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

type config struct {
	Console        string `json:"console"`
	Profile        int    `json:"profile"`
	AutoFullscreen bool   `json:"auto_fullscreen"`
}

func baseDir() string {
	p, e := os.Executable()
	if e != nil {
		return "."
	}
	return filepath.Dir(p)
}
func loadConfig() config {
	c := config{AutoFullscreen: true}
	b, e := os.ReadFile(filepath.Join(baseDir(), "config.json"))
	if e == nil {
		_ = json.Unmarshal(b, &c)
	}
	if c.Profile < 0 || c.Profile >= len(profiles) {
		c.Profile = 0
	}
	if c.Console != "" && !filepath.IsAbs(c.Console) {
		c.Console = filepath.Join(baseDir(), c.Console)
	}
	if !isConsole(c.Console) {
		c.Console = findConsole()
	}
	return c
}
func saveConfig(c config) error {
	if c.Console != "" {
		if rel, e := filepath.Rel(baseDir(), c.Console); e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			c.Console = rel
		}
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	p := filepath.Join(baseDir(), "config.json")
	if e = os.WriteFile(p+".tmp", b, 0600); e != nil {
		return e
	}
	return os.Rename(p+".tmp", p)
}
func exists(p string) bool { s, e := os.Stat(p); return e == nil && !s.IsDir() }
func isConsole(p string) bool {
	n := strings.ToLower(filepath.Base(p))
	return (n == "ldconsole.exe" || n == "dnconsole.exe") && exists(p)
}
func findConsole() string {
	roots := []string{filepath.Join(baseDir(), "Engine", "LDPlayer"), filepath.Join(baseDir(), "Engine"), baseDir()}
	for _, drive := range []string{os.Getenv("SystemDrive") + `\`, `C:\`, `D:\`, `E:\`, `F:\`} {
		for _, f := range []string{`LDPlayer\LDPlayer14`, `LDPlayer\LDPlayer9`, `LDPlayer14`, `LDPlayer9`, `leidian\LDPlayer14`, `leidian\LDPlayer9`, `Program Files\LDPlayer\LDPlayer14`, `Program Files\LDPlayer\LDPlayer9`} {
			roots = append(roots, filepath.Join(drive, f))
		}
	}
	for _, r := range roots {
		for _, n := range []string{"ldconsole.exe", "dnconsole.exe"} {
			p := filepath.Join(r, n)
			if isConsole(p) {
				return p
			}
		}
	}
	return ""
}
func runRaw(exe string, timeout time.Duration, args ...string) ([]byte, string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = filepath.Dir(exe)
	cmd.WaitDelay = 2 * time.Second
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	var o, e bytes.Buffer
	cmd.Stdout = &o
	cmd.Stderr = &e
	err := cmd.Run()
	if ctx.Err() != nil {
		err = fmt.Errorf("batas waktu %s terlampaui", timeout)
	}
	return o.Bytes(), strings.TrimSpace(e.String()), err
}
func runText(exe string, timeout time.Duration, args ...string) (string, error) {
	o, s, e := runRaw(exe, timeout, args...)
	out := strings.TrimSpace(string(o))
	if s != "" {
		if out != "" {
			out += "\n"
		}
		out += s
	}
	if e != nil {
		return out, fmt.Errorf("%s: %w (%s)", filepath.Base(exe), e, out)
	}
	return out, nil
}
func cli(c config, timeout time.Duration, args ...string) (string, error) {
	if !isConsole(c.Console) {
		return "", errors.New("Engine LDPlayer belum dipilih. Instal dari situs resmi atau pilih ldconsole.exe.")
	}
	return runText(c.Console, timeout, args...)
}
func list(c config) ([]instance, error) {
	s, e := cli(c, 15*time.Second, "list2")
	if e != nil {
		return nil, e
	}
	xs := parseList(s)
	if len(xs) == 0 {
		return nil, fmt.Errorf("Tidak ada instance valid dari list2. Output: %s", s)
	}
	return xs, nil
}
func current(c config) (instance, error) {
	xs, e := list(c)
	if e != nil {
		return instance{}, e
	}
	return target(xs)
}
func waitState(c config, on bool, timeout time.Duration) (instance, error) {
	end := time.Now().Add(timeout)
	for time.Now().Before(end) {
		x, e := current(c)
		if e == nil {
			if on && x.running && x.hwnd != 0 {
				return x, nil
			}
			if !on && !active(x) {
				return x, nil
			}
		}
		time.Sleep(1500 * time.Millisecond)
	}
	return instance{}, errors.New("Status emulator belum terkonfirmasi; periksa jendela LDPlayer dan gunakan Cek status.")
}
func ready(c config) (instance, error) {
	x, e := current(c)
	if e != nil {
		return x, e
	}
	if !x.running {
		return x, errors.New("Android belum berjalan. Klik Jalankan Android terlebih dahulu.")
	}
	return x, nil
}
func adbPath(c config) string {
	for _, p := range []string{filepath.Join(filepath.Dir(c.Console), "adb.exe"), filepath.Join(filepath.Dir(c.Console), "platform-tools", "adb.exe")} {
		if exists(p) {
			return p
		}
	}
	return ""
}
func adbReady(c config) (string, error) {
	if _, e := ready(c); e != nil {
		return "", e
	}
	p := adbPath(c)
	if p == "" {
		return "", errors.New("adb.exe bawaan LDPlayer tidak ditemukan. Periksa instalasi resmi.")
	}
	check := func() (string, error) {
		return runText(p, 10*time.Second, "-s", "127.0.0.1:5555", "shell", "getprop", "sys.boot_completed")
	}
	s, e := check()
	if e != nil || strings.TrimSpace(s) != "1" {
		_, _ = runText(p, 10*time.Second, "connect", "127.0.0.1:5555")
		s, e = check()
	}
	if e != nil || strings.TrimSpace(s) != "1" {
		return "", fmt.Errorf("ADB belum siap. Pastikan ADB lokal aktif di Settings LDPlayer dan Android selesai boot. Output: %s", s)
	}
	return p, nil
}
func adb(c config, timeout time.Duration, args ...string) (string, error) {
	p, e := adbReady(c)
	if e != nil {
		return "", e
	}
	return runText(p, timeout, append([]string{"-s", "127.0.0.1:5555"}, args...)...)
}
func commandFailure(out string) bool {
	s := strings.ToLower(strings.TrimSpace(out))
	return strings.HasPrefix(s, "error") || strings.HasPrefix(s, "failed") || strings.HasPrefix(s, "failure") || strings.Contains(s, "unknown command") || strings.Contains(s, "invalid parameter")
}
func checkedCLI(c config, timeout time.Duration, args ...string) (string, error) {
	s, e := cli(c, timeout, args...)
	if e == nil && commandFailure(s) {
		e = fmt.Errorf("LDPlayer melaporkan kegagalan: %s", s)
	}
	return s, e
}
func dataFile(folder, ext string) (string, error) {
	p := filepath.Join(baseDir(), folder)
	if e := os.MkdirAll(p, 0700); e != nil {
		return "", e
	}
	return filepath.Join(p, time.Now().Format("20060102-150405.000")+ext), nil
}
