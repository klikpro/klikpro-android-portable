# Klikpro Android Portable v0.2.3

Aplikasi native Windows x64 untuk belajar dan menguji APK, dengan satu perangkat Android 14 x86-64. Tidak menggunakan LDPlayer atau Android Studio. Engine resmi Google Android Emulator (berbasis QEMU) dan SDK dipasang ke folder lokal saat setup pertama, bukan didistribusikan ulang.

**Status:** integration preview. CI menguji kode, kompilasi, sintaks setup, unduhan nyata JDK/command-line tools beserta SHA256 pada PowerShell 5.1 dan integritas ZIP; instalasi image Android, boot, fullscreen dan performa pada PC nyata belum terverifikasi.

## Cara membuka — satu klik

Unduh artifact **KlikproAndroid-OneClick-Windows-x64** dari [GitHub Actions](https://github.com/klikpro/klikpro-android-portable/actions). Ekstrak satu kali ke folder yang dapat ditulis, misalnya C:\KlikproAndroid. Cukup klik **KlikproAndroid.exe**.

- Jika engine belum tersedia, EXE meminta izin unduhan sekali, membuka setup SDK dari script yang ditanamkan dalam EXE, dan menampilkan persetujuan lisensi resmi di console. Setelah selesai, langsung boot Android tanpa menekan tombol start atau Enter tambahan.
- Jika engine sudah ada, Android langsung boot dengan profil terakhir (Eco default), fullscreen otomatis; panel launcher diminimalkan. Klik EXE kembali untuk membawa instance yang sama ke depan, bukan membuat Android baru.
- Alt+Tab atau taskbar membuka panel APK, screenshot, log, profil dan pengaturan. Opsional: jalankan dengan argumen `--tools` untuk membuka panel saja.
- Windows 10/11 x64, VT-x/AMD-V aktif dan Windows Hypervisor Platform (WHPX) wajib. Jika belum aktif, ikuti panduan dan restart. Tidak ada perubahan fitur Windows otomatis atau fallback virtualisasi software.
- Penggunaan pertama perlu internet dan minimal 15 GB disk bebas. Paket EXE awal kecil, tetapi engine/image diunduh beberapa GB. EXE belum ditandatangani: periksa checksum SHA256 dan source.
- Tarik satu APK ke panel atau gunakan tombol Instal/update APK. Update memakai adb install -r dan tidak menghapus data yang kompatibel. APK signature berbeda tidak otomatis di-uninstall.
- Data tersimpan di folder lokal. Jangan pindahkan Engine/Data saat Android aktif. Tidak perlu Android Studio atau LDPlayer.

Paket source lengkap tetap tersedia melalui artifact **Klikpro-Android-Portable-Windows-x64**. Tidak perlu menjalankan script PowerShell sendiri. Setup menampilkan log kegagalan di panel dan Logs/setup-android.txt. Jika kebijakan PowerShell organisasi melarang script lokal, ikuti aturan administrator; launcher tidak melewatinya.

## Profil dan optimasi

| Profil | vCPU | RAM virtual | Resolusi internal |
|---|---:|---:|---|
| Eco (default) | 2 | 2048 MB | 1280 x 720, 160 dpi |
| Balanced | 4 | 4096 MB | 1920 x 1080, 240 dpi |

- Akselerasi VM WHPX dan GPU host wajib; tidak ada fallback CPU otomatis.
- Android 14 Google APIs x86-64, tanpa Play Store (bukan image Play Store). Bukan HyperOS atau emulasi Snapdragon.
- Target 30 Hz melalui hw.lcd.vsync, bukan jaminan batas FPS. Audio dan kamera virtual dimatikan pada preview ini.
- Userdata persisten dengan disk virtual 8 GB; no-snapshot/cold boot, agar tidak memerlukan snapshot RAM besar. Boot dingin dapat lebih lambat.
- Tidak ada polling kontinu, multi-instance, Electron, iklan, atau database online.
- ADB menggunakan port emulator 5580 dan serial emulator-5580, dengan verifikasi nama AVD serta jendela engine lokal. ADB server resmi dapat tetap hidup dan dibagi dengan alat pengembangan lain.
- Pengaturan CPU/RAM berlaku saat Android dihentikan dan diluncurkan kembali.
- APK ARM-only, Play Integrity, layanan OEM, fitur audio/kamera, dan APK split belum dijamin kompatibel.

## Struktur lokal

Engine/SDK: emulator, platform-tools, system image; Engine/JDK: Java khusus setup. Data/avd: perangkat dan userdata; Data/android-home: konfigurasi Android. Script setup yang ditanamkan dalam EXE (source/Setup-Android.ps1) memakai URL resmi dan checksum arsip command-line tools dan JDK. SDK Manager mengelola pemasangan SDK serta lisensi. JDK tidak dijalankan saat emulator beroperasi. Data dan engine tidak masuk Git.

Untuk pindah PC: hentikan Android, salin folder aplikasi/Engine/Data/config.json, pastikan WHPX tersedia pada PC tujuan. Launcher memperbaiki path AVD sebelum boot; pemindahan penuh masih perlu diuji. Jangan salin userdata saat emulator aktif. Backup/restore otomatis belum tersedia pada versi ini.

## Build dan pengembangan

Go 1.22+, source/build.cmd atau CI Windows. Artifact OneClick berisi EXE dan checksum; paket lengkap berisi source dan dokumentasi. Engine tidak dibundel. 
- https://developer.android.com/studio
- https://developer.android.com/tools/sdkmanager
- https://developer.android.com/studio/run/emulator-commandline
- https://developer.android.com/studio/run/emulator-acceleration
- https://adoptium.net/temurin/releases/?version=21

Versi 0.1.0 berbasis LDPlayer tidak digunakan lagi; kode lama tetap ada dalam riwayat Git.

## Perbaikan v0.2.2

Memperbaiki `Invalid published SHA256` pada bootstrap Java. Gunakan API resmi Eclipse Adoptium untuk mendapatkan URL arsip Temurin JDK 21 dan checksum dari satu rilis. Download/metadata dicoba ulang hingga tiga kali. Hash tetap wajib cocok sebelum ekstraksi. Kesalahan tahap setup tampil langsung di launcher dan Logs/setup-error.txt. Ganti EXE lama di folder yang sama; jangan hapus Engine/Data. CI menjalankan bootstrap asli dengan PowerShell 5.1 tanpa menerima lisensi Android secara otomatis.

## Perbaikan v0.2.3

Ekstraksi JDK/Google tools sekarang menggunakan extractor Go native yang ditanamkan dalam EXE, bukan Expand-Archive PowerShell 5.1. Mendukung path Windows di atas 260 karakter tanpa mengubah registry. ZIP yang sudah diunduh digunakan kembali jika hash sesuai; staging baru menghindari sisa ekstraksi gagal. Data Android tidak dihapus. CI menguji file panjang, checksum salah, penolakan path berbahaya, serta unduhan dan sdkmanager nyata dalam folder bertingkat menyerupai Downloads.
