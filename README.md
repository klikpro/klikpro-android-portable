# Klikpro Android Portable v0.2.0

Aplikasi native Windows x64 untuk belajar dan menguji APK, dengan satu perangkat Android 14 x86-64. Tidak menggunakan LDPlayer atau Android Studio. Engine resmi Google Android Emulator (berbasis QEMU) dan SDK dipasang ke folder lokal saat setup pertama, bukan didistribusikan ulang.

**Status:** integration preview. CI menguji kode, kompilasi, sintaks setup, dan integritas ZIP; setup jaringan, boot Android, fullscreen dan performa pada PC nyata belum terverifikasi.

## Download dan mulai

1. Ambil artifact build terbaru di [GitHub Actions](https://github.com/klikpro/klikpro-android-portable/actions). Ekstrak kedua lapisan ZIP ke folder lokal yang dapat ditulis, misalnya C:\KlikproAndroid. Jangan jalankan langsung dari ZIP. EXE belum ditandatangani; periksa SHA256.
2. Pastikan Windows 10/11 x64, virtualisasi VT-x/AMD-V aktif di BIOS, dan **Windows Hypervisor Platform (WHPX)** aktif di Turn Windows features on or off. Restart jika diperlukan. Launcher menolak fallback virtualisasi software.
3. Jalankan KlikproAndroid.exe dan klik **Setup Android**. Internet dan ruang disk kosong minimal 15 GB untuk proses setup awal. Ikuti prompt persetujuan lisensi Google; jangan tutup proses. SDK resmi, platform-tools, emulator, image Android, dan JDK portable diunduh otomatis. ZIP awal kecil, tetapi komponen engine dan image berukuran beberapa GB. Setup memerlukan waktu dan bandwidth.
4. Jika PowerShell menolak script karena mark-of-the-web, verifikasi hash dan source terlebih dulu, lalu buka Properties ZIP dan gunakan Unblock sebelum ekstraksi ulang, atau Unblock-File pada Setup-Android.ps1 yang sudah diverifikasi. Tidak perlu mengubah execution policy sistem.
5. Pilih **Eco**, klik **Jalankan Android**. Fullscreen borderless dicoba otomatis pada jendela emulator lokal. Alt+Tab kembali ke launcher; tombol Fullscreen mengembalikan ukuran sebelumnya. Jika tidak berhasil, maximize emulator secara manual; UI portrait tetap mengikuti rasio aspek dan kebijakan aplikasi.
6. Setelah ADB siap, drag satu file APK ke launcher atau klik Instal/update APK. Instal memakai adb install -r dan tidak menghapus data aplikasi yang kompatibel. APK dengan signature berbeda tidak otomatis di-uninstall. Perintah pembukaan aplikasi dilakukan jika package diketahui.
7. Screenshot, ekspor snapshot Logcat (termasuk crash buffer), cek CPU/RAM proses jendela emulator, buka folder Data/Logs. Tutup Android sebelum memindahkan folder. Tutup launcher untuk menghentikan perangkat yang diluncurkan dari launcher.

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

Engine/SDK: emulator, platform-tools, system image; Engine/JDK: Java khusus setup. Data/avd: perangkat dan userdata; Data/android-home: konfigurasi Android. Setup-Android.ps1 memakai URL resmi dan checksum arsip command-line tools dan JDK. SDK Manager mengelola pemasangan SDK serta lisensi. JDK tidak dijalankan saat emulator beroperasi. Data dan engine tidak masuk Git.

Untuk pindah PC: hentikan Android, salin folder aplikasi/Engine/Data/config.json, pastikan WHPX tersedia pada PC tujuan. Launcher memperbaiki path AVD sebelum boot; pemindahan penuh masih perlu diuji. Jangan salin userdata saat emulator aktif. Backup/restore otomatis belum tersedia pada versi ini.

## Build dan pengembangan

Go 1.22+, source/build.cmd atau CI Windows. ZIP berisi launcher, script setup, source, dokumentasi dan checksum. Engine tidak dibundel. 
- https://developer.android.com/studio
- https://developer.android.com/tools/sdkmanager
- https://developer.android.com/studio/run/emulator-commandline
- https://developer.android.com/studio/run/emulator-acceleration
- https://learn.microsoft.com/en-us/java/openjdk/download

Versi 0.1.0 berbasis LDPlayer tidak digunakan lagi; kode lama tetap ada dalam riwayat Git.
