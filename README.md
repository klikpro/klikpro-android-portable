# Klikpro Android Portable v0.1.0

Launcher native Windows 10/11 x64 untuk pengujian APK dengan satu instance LDPlayer. Prioritas: ringan, fullscreen landscape tanpa bingkai HP, konfigurasi lokal, dan tidak ada pemantauan terus-menerus.

> **Engine integration preview:** launcher portable, bukan emulator mandiri. LDPlayer resmi dan driver virtualisasinya tidak disertakan. Boot, fullscreen, kompatibilitas APK dan benchmark CPU/RAM pada Windows masih memerlukan uji nyata.

## Download

Buka [GitHub Actions](https://github.com/klikpro/klikpro-android-portable/actions), pilih build Windows x64 yang berhasil, dan unduh artifact **Klikpro-Android-Portable-Windows-x64**. Ekstrak artifact lalu ekstrak ZIP portable di dalamnya. EXE belum ditandatangani secara digital; verifikasi hash SHA256 dan source sebelum menjalankan.

## Penggunaan

1. Instal [LDPlayer resmi](https://www.ldplayer.net/) (14 atau 9 sesuai kompatibilitas), jalankan sekali untuk membuat instance default index 0. Aktifkan ADB lokal, Low Resources jika tersedia, dan FPS 30 melalui Settings. Tutup LDPlayer.
2. Ekstrak ZIP ke folder lokal yang bisa ditulis. Jalankan KlikproAndroid.exe.
3. Pilih ldconsole.exe atau dnconsole.exe dari instalasi resmi jika deteksi otomatis tidak menemukan engine.
4. Pilih profil Eco, lalu klik Jalankan Android. F11 mengaktifkan fullscreen pada LDPlayer jika Windows menolak percobaan otomatis. Alt+Tab kembali ke launcher. Rasio aspek tetap mengikuti engine.
5. Setelah Android dan ADB siap, drag satu file .apk ke launcher atau klik Instal / update APK. Update memakai install -r, tidak menghapus data jika signature cocok; APK dengan signature berbeda tidak di-uninstall otomatis. Split APK, .apks dan .xapk belum didukung.
6. Gunakan Cek status / resource, Screenshot, atau Ekspor Logcat. Pengukuran CPU/RAM hanya mencakup PID yang dilaporkan engine, bukan seluruh service. Ekspor logcat adalah snapshot, bukan live.
7. Hentikan instance sebelum backup/restore. Restore mengganti data index 0 dan meminta konfirmasi. Cadangkan data sebelum mencoba restore; gunakan versi engine yang sama.

## Profil

| Mode | vCPU | RAM virtual | Resolusi internal |
|---|---:|---:|---|
| Eco (default) | 2 | 2048 MB | 1280 x 720, 160 DPI |
| Balanced | 4 | 4096 MB | 1920 x 1080, 240 DPI |

FPS 30, GPU acceleration, kapasitas disk dan mode Low Resources ditentukan melalui pengaturan LDPlayer resmi. Fullscreen tidak memaksa render pada resolusi monitor. Launcher mengelola hanya instance index 0; tidak menghentikan instance lain atau service bersama. Saat keluar, launcher meminta konfirmasi untuk menutup instance yang dimulainya.

## Build

Pasang Go 1.22 atau lebih baru. Jalankan source/build.cmd di Windows. CI menguji source, menjalankan go vet, membangun Windows x64 tanpa CGO, membuat SHA256 dan paket ZIP. Build tidak mengunduh atau memasang engine.

## Batasan

- Engine, driver dan data Android tetap di lokasi instalasi resmi. Portabilitas engine penuh belum terverifikasi.
- Tidak ada klaim HyperOS, chipset Snapdragon atau Android versi tertentu di luar dukungan engine yang dipakai.
- Tidak ada pengaturan FPS otomatis, live logcat, perekaman layar, quick boot/snapshot otomatis, atau idle scaling dalam preview ini.
- Backup dan log bisa berisi data pribadi: simpan lokal dan periksa sebelum dibagikan.
- ADB server atau driver resmi dapat tetap aktif setelah instance berhenti. Launcher tidak melakukan force-kill terhadap proses bersama.
- Pengujian Windows dengan LDPlayer sesungguhnya wajib dilakukan sebelum menyebut versi stabil.

## Sumber engine

- https://www.ldplayer.net/support/introduction-to-ldplayer-command-line-interface.html
- https://www.ldplayer.net/other/terms-of-use.html
