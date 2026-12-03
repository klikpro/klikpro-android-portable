package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// extractVerifiedZIP uses Go's long-path-aware filesystem operations. The
// destination must be a fresh private staging directory. Never extract links,
// device files, absolute paths, Windows stream names, or traversal entries.
func extractVerifiedZIP(archive, dest, expected string) error {
	want, err := hex.DecodeString(expected)
	if err != nil || len(want) != sha256.Size {
		return errors.New("invalid expected archive SHA256")
	}
	f, err := os.Open(archive)
	if err != nil { return err }
	defer f.Close()
	info, err := f.Stat()
	if err != nil { return err }
	if !info.Mode().IsRegular() { return errors.New("archive is not a regular file") }
	h := sha256.New()
	if _, err = io.Copy(h, f); err != nil { return err }
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), expected) {
		return errors.New("archive SHA256 mismatch; extraction refused")
	}
	z, err := zip.NewReader(f, info.Size())
	if err != nil { return err }
	const maxTotal uint64 = 4 << 30
	var total uint64
	if len(z.File) > 50000 { return errors.New("too many archive entries") }
	for _, entry := range z.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if name == "." || !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") || !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("unsafe archive entry: %q", entry.Name)
		}
		for _, part := range strings.Split(name, "/") {
			if strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") || strings.ContainsAny(part, "<>\"|?*") {
				return fmt.Errorf("unsafe Windows archive name: %q", name)
			}
		}
		mode := entry.Mode()
		if !mode.IsDir() && !mode.IsRegular() {
			return fmt.Errorf("unsupported archive entry type: %q", name)
		}
		if entry.UncompressedSize64 > maxTotal-total {
			return errors.New("archive exceeds safe expanded size")
		}
		total += entry.UncompressedSize64
		target := filepath.Join(dest, filepath.FromSlash(name))
		if entry.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil { return fmt.Errorf("mkdir %q: %w", name, err) }
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil { return fmt.Errorf("mkdir %q: %w", name, err) }
		if err := extractOne(entry, target); err != nil { return fmt.Errorf("extract %q: %w", name, err) }
	}
	return nil
}

func extractOne(entry *zip.File, target string) error {
	in, err := entry.Open()
	if err != nil { return err }
	defer in.Close()
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil { return err }
	n, copyErr := io.Copy(out, io.LimitReader(in, int64(entry.UncompressedSize64)+1))
	closeErr := out.Close()
	if copyErr != nil { return copyErr }
	if closeErr != nil { return closeErr }
	if uint64(n) != entry.UncompressedSize64 { return errors.New("archive entry size mismatch") }
	return nil
}

func regularFile(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// Install only these two known bootstrap archives, under the EXE's folder.
// A fresh staging directory avoids failed PowerShell extraction leftovers.
func installBootstrap(root, kind, expected string) error {
	work := filepath.Join(root, "Engine", ".setup-temp")
	var archive, dest string
	switch kind {
	case "jdk":
		archive = filepath.Join(work, "jdk.zip")
		dest = filepath.Join(root, "Engine", "JDK")
	case "tools":
		archive = filepath.Join(work, "cmdline-tools.zip")
		dest = filepath.Join(root, "Engine", "SDK", "cmdline-tools", "latest")
	default:
		return errors.New("unknown bootstrap component")
	}
	if err := os.MkdirAll(work, 0700); err != nil { return err }
	stage, err := os.MkdirTemp(work, "native-")
	if err != nil { return err }
	defer os.RemoveAll(stage)
	if err := extractVerifiedZIP(archive, stage, expected); err != nil { return err }
	var source string
	if kind == "tools" {
		source = filepath.Join(stage, "cmdline-tools")
		if !regularFile(filepath.Join(source, "bin", "sdkmanager.bat")) ||
			!regularFile(filepath.Join(source, "bin", "avdmanager.bat")) ||
			!regularFile(filepath.Join(source, "source.properties")) {
			return errors.New("unexpected command-line tools archive structure")
		}
	} else {
		entries, err := os.ReadDir(stage)
		if err != nil { return err }
		for _, entry := range entries {
			candidate := filepath.Join(stage, entry.Name())
			if entry.IsDir() && regularFile(filepath.Join(candidate, "bin", "java.exe")) &&
				regularFile(filepath.Join(candidate, "release")) {
				if source != "" { return errors.New("multiple JDK roots in archive") }
				source = candidate
			}
		}
		if source == "" { return errors.New("unexpected JDK archive structure") }
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil { return err }
	// Preserve a pre-existing partial installation rather than deleting it.
	var backup string
	if _, err := os.Lstat(dest); err == nil {
		backupDir, err := os.MkdirTemp(work, "previous-"+kind+"-")
		if err != nil { return err }
		backup = filepath.Join(backupDir, "component")
		if err := os.Rename(dest, backup); err != nil { return fmt.Errorf("preserve previous component: %w", err) }
	} else if !os.IsNotExist(err) { return err }
	if err := os.Rename(source, dest); err != nil {
		if backup != "" {
			if restoreErr := os.Rename(backup, dest); restoreErr != nil {
				return fmt.Errorf("install failed: %v; previous component preserved at %s (restore error: %v)", err, backup, restoreErr)
			}
		}
		return fmt.Errorf("install component: %w", err)
	}
	// Archive is removed only after a verified installation. Old partial
	// extraction trees are not used; best-effort cleanup does not fail setup.
	_ = os.Remove(archive)
	legacy := "tools-unpack"
	if kind == "jdk" { legacy = "jdk-unpack" }
	_ = os.RemoveAll(filepath.Join(work, legacy))
	return nil
}
