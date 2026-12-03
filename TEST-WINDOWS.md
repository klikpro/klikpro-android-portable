# Checklist uji Windows v0.2.1

- [ ] Periksa ZIP dan SHA256; jalankan launcher Windows x64.
- [ ] Klik EXE saja dari folder baru: prompt unduhan muncul, console lisensi dapat menerima input, setup selesai lalu Android otomatis boot.
- [ ] Klik EXE lagi setelah engine siap: tidak ada setup atau klik start; satu instance saja.
- [ ] Klik EXE lagi saat Android aktif: instance yang sama ditampilkan; panel dapat diakses melalui taskbar.
- [ ] Tolak izin setup atau simulasikan unduhan gagal: Android tidak boot, pesan jelas, data lama tidak dihapus.
- [ ] WHPX aktif; jika tidak, launcher menolak start dan memberi panduan.
- [ ] Eco boot Android 14, 2 core, 2 GB, 720p.
- [ ] Fullscreen borderless dan toggle/Alt+Tab; aplikasi portrait tidak terdistorsi.
- [ ] Instal APK dan update signature sama; data tetap ada.
- [ ] APK signature berbeda tidak menghapus data; perangkat ADB lain tidak disentuh.
- [ ] Screenshot PNG dan ekspor Logcat dapat dibuka.
- [ ] Catat CPU/RAM total melalui Task Manager saat idle 3 menit dan saat APK aktif, bandingkan LDPlayer pada PC sama bila ingin.
- [ ] Stop, restart, data bertahan; saat launcher ditutup, emulator yang dimulainya berhenti.
- [ ] Pindahkan folder setelah stop ke PC kedua; uji WHPX dan path data.
- [ ] Jika boot gagal, periksa Logs/*.engine.txt dan setup-android.txt.

CI tidak menjalankan setup unduhan penuh, virtualisasi, ADB, benchmark, atau UI interaktif.
