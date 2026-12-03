# Checklist Windows / LDPlayer

Gunakan PC Windows dengan virtualisasi dan LDPlayer resmi. Uji dengan APK dan data non-produksi.

- [ ] Launcher terbuka dan engine terdeteksi.
- [ ] Cek status menunjukkan index 0, tidak menyentuh instance lain.
- [ ] Boot Eco dari keadaan mati; verifikasi CPU 2/RAM 2 GB/resolusi 720p di Settings.
- [ ] Jika Eco gagal, coba Balanced.
- [ ] Fullscreen F11 memenuhi monitor; portrait tetap proporsional.
- [ ] ADB lokal aktif dan Android selesai boot.
- [ ] Instal APK, jalankan app, update dengan signature sama; data tetap tersedia.
- [ ] APK signature berbeda ditolak tanpa uninstall otomatis.
- [ ] Screenshot PNG, ekspor logcat dan crash buffer berfungsi.
- [ ] Ukur CPU/RAM total di Task Manager saat idle 3 menit dan saat APK aktif.
- [ ] Stop dan relaunch; data app bertahan.
- [ ] Backup/restore dengan data uji berhasil.
- [ ] Tutup launcher setelah memulai Android; instance 0 berhenti.
- [ ] Uji pemindahan launcher dan backup pada PC kedua dengan engine resmi yang sesuai.

CI menguji unit test, vet, kompilasi dan integritas ZIP. CI tidak menguji driver/virtualisasi atau boot LDPlayer.
