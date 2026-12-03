# Klikpro Android v0.3.0 — LDPlayer Edition

One-click startup Windows x64 untuk satu Android berbasis LDPlayer 9 (Android 9).
Versi ini tidak memakai Google Android Emulator, Java, Android SDK, PowerShell
extraction, atau Electron. Branch ini terpisah dari proyek Google yang dihentikan.

## Cara pakai

Ekstrak artifact OneClick, lalu klik KlikproAndroid.exe.
- Jika LDPlayer 9 sudah ada: launcher mendeteksi folder lokal atau instalasi
  Windows. Persetujuan penggunaan instance default dan profil Eco hanya pertama.
- Jika belum ada: launcher mengunduh installer resmi dari URL yang didokumentasikan
  LDPlayer, memverifikasi Authenticode, dan membuka installer setelah konfirmasi.
  Tinjau lisensi, opsi pemasangan, UAC dan kebutuhan virtualisasi sendiri. Pilih
  Custom Install ke Engine\LDPlayer9 di folder aplikasi jika memungkinkan.
  Installer dapat memerlukan reboot. Tidak ada silent install tanpa persetujuan.
- Setelah engine siap, EXE membuka instance 0 dan mencoba fullscreen resmi F11.
  Tidak menjalankan instance kedua dan tidak menghentikan instance lain.
- Setelah Android siap, proses Klikpro berhenti. Tidak ada launcher yang tinggal
  di background. Untuk membuka lagi, cukup klik EXE. Gunakan fitur drag & drop APK
  dan Settings bawaan LDPlayer. F11 kembali ke jendela normal.
- Profil Eco diterapkan saat instance 0 berhenti pertama kali: CPU 2 core, RAM
  virtual 2048 MB, resolusi 1280x720/160 DPI, auto-rotate. Jika emulator sudah
  berjalan saat pertama terdeteksi, profil diterapkan saat boot dingin berikutnya.
  Set 30 FPS pada Settings LDPlayer jika diperlukan. Tidak mengubah FPS dengan
  parameter yang tidak terdokumentasi. Konfigurasi pengguna berikutnya dihormati.
- Jika LDPlayer terpasang di lokasi khusus, pilih ldconsole.exe/dnconsole.exe
  melalui dialog saat deteksi gagal. Log: Logs/ldplayer-start.log.

## Batasan portabilitas

EXE Klikpro portable; engine resmi diinstal sekali. Engine dapat berada di folder
Engine jika installer mendukung lokasi itu. Driver, service, registry, dan data
LDPlayer mengikuti pemasangan resminya. Menyalin folder antar-PC tidak menjamin
engine berjalan tanpa setup driver/virtualisasi. Jangan salin data saat Android
berjalan; gunakan fitur backup/restore resmi LDPlayer untuk pemindahan data.

Tidak ada engine/installer LDPlayer yang didistribusikan di repo atau artifact.
Tidak mengubah binary, menghapus iklan, menyembunyikan atribusi, atau mem-bypass
lisensi. Klikpro bukan produk resmi LDPlayer. Untuk distribusi engine terintegrasi
atau modifikasi binary diperlukan izin pemegang lisensi.

Android 9 dapat gagal menjalankan APK yang memerlukan API lebih tinggi. CPU/RAM,
FPS, kompatibilitas, UAC, pemasangan, dan fullscreen harus diuji pada Windows nyata.
Launcher belum ditandatangani digital. Periksa SHA256 sebelum menjalankannya.
CI memverifikasi installer resmi (tidak menjalankannya), unit tests, vet, EXE dan ZIP.

Sumber:
https://www.ldplayer.net/support/ldplayer9-faster-higher-smother-android-emulator.html
https://www.ldplayer.net/support/introduction-to-ldplayer-command-line-interface.html
https://www.ldplayer.net/support/tips-for-using-ldplayer.html
https://www.ldplayer.net/other/terms-of-use.html
