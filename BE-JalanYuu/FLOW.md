# Alur Sistem & Arsitektur Backend — JalanYuuu

Dokumen ini merangkum alur sistem, desain database, kontrol akses (RBAC), sistem 5 level otomatis, dan daftar endpoint API berdasarkan `prd_jalanyuuu.md`.

---

## 1. Arsitektur & Penyimpanan Data

Backend dibangun dengan **Go (Gin)** dan menggunakan dua database sesuai konfigurasi `JalanYuu-Server`:
1. **PostgreSQL (`jalanyuupgdb`)**:
   - Data relasional & transaksional: `users`, `categories`, `destinations`, `saved_destinations`, `reviews`, `trips`, `owner_claims`, `reports`.
   - Kalkulasi jarak (Haversine) untuk **Live Time Maps**, **Top 5 Rating**, **Top 10 Rekomendasi**, serta pencatatan jarak tempuh perjalanan.
2. **MongoDB (`jalanyuumdb`)**:
   - `destination_photos`: Galeri wisata dengan prioritas urutan (foto resmi Owner → kontributor level tinggi → pengunjung biasa) dan dukungan moderasi laporan.
   - `activity_logs`: Jejak aktivitas pengguna untuk audit & analitik.

---

## 2. Pembagian Peran (RBAC)

| Peran | Hak Akses Utama |
| --- | --- |
| **Guest** | Akses endpoint publik: Live Time Maps (`GET /maps/nearby`), Pencarian (`GET /destinations`), Top 5 Rating (`GET /destinations/top-rating`), Detail & Gallery Wisata (`GET /destinations/:id`, `GET /destinations/:id/gallery`), Kategori (`GET /categories`). |
| **User** | Semua akses Guest + Registrasi/Login, Profil & Progres Level, Simpan Destinasi & Folder (Looker+), Tulis Ulasan & Unggah Foto, Mulai/Selesai Perjalanan, Ajukan Klaim Owner, Lapor Ulasan/Foto. |
| **Owner** | Semua akses User + Tambah destinasi baru, perbarui/konfirmasi info operasional & kondisi terkini destinasi miliknya (`PUT /owner/destinations/:id`, `PATCH /owner/destinations/:id/condition`), balas ulasan di destinasinya (`POST /owner/reviews/:id/reply`), unggah foto resmi. **Dibatasi** hanya untuk destinasi yang dimiliki. |
| **Admin** | Verifikasi pengajuan klaim Owner (`GET /admin/owner-claims`, `PATCH /admin/owner-claims/:id`), moderasi destinasi baru (`PATCH /admin/destinations/:id/status`), moderasi laporan ulasan/foto (`GET /admin/reports`, `PATCH /admin/reports/:id`), kelola kategori & ikon (`POST/PUT/DELETE /admin/categories`). |

---

## 3. Sistem 5 Level Otomatis (UC-09)

Evaluasi level berjalan otomatis dari tingkat tertinggi ke terendah setiap kali user menyimpan destinasi, menulis ulasan, atau menyelesaikan perjalanan:

1. **Level 5 — Traveler**: Minimal **15 perjalanan** dengan jarak `>= 40 km` **DAN** minimal **50 ulasan destinasi**.
   - *Benefit*: Bobot pengaruh tertinggi pada Top 5/Top 10, akses awal fitur baru, prioritas pengajuan tempat baru.
2. **Level 4 — Guider**: Lebih dari **20 perjalanan** (`>= 21`) dengan jarak `>= 15 km` per perjalanan.
   - *Benefit*: Lencana Guider, membuat rute perjalanan publik, dan dapat menandai kondisi lapangan terkini.
3. **Level 3 — Reviewer**: Minimal **30 ulasan destinasi**.
   - *Benefit*: Lencana Reviewer, foto ulasan diprioritaskan di Gallery Wisata, bobot ulasan lebih besar di rekomendasi.
4. **Level 2 — Looker**: Minimal **45 destinasi tersimpan**.
   - *Benefit*: Membuka fitur pengelompokan daftar simpan menjadi folder pilihan.
5. **Level 1 — NewBee**: Kondisi awal / `< 45` destinasi tersimpan.

---

## 4. Alur Utama (End-to-End Flow)

### A. Alur Eksplorasi hingga Naik Level (UC-01 s.d. UC-09)
```
Guest/User -> Izinkan Lokasi (lat, lng)
  -> GET /api/v1/maps/nearby (Live Time Maps + Icon Kategori)
  -> GET /api/v1/destinations/top-rating (Top 5 Rating sekitar)
  -> GET /api/v1/destinations/recommendations (Top 10 Rekomendasi Tersesuaikan)
  -> GET /api/v1/destinations?q=...&category_id=...&max_distance_km=...&min_rating=...&is_open_now=true
  -> GET /api/v1/destinations/:id (Detail, Estimasi Jarak/Waktu, Kondisi Terkini, Ulasan, Gallery)
  -> [Login Required]
     ├─ POST /api/v1/saved-destinations (Simpan -> Trigger Recalculate Level -> Looker)
     ├─ POST /api/v1/trips/start -> POST /api/v1/trips/:id/complete (Catat Jarak -> Trigger Recalculate Level -> Guider/Traveler)
     └─ POST /api/v1/destinations/:id/reviews + POST /api/v1/destinations/:id/gallery (Ulasan/Foto -> Trigger Recalculate Level -> Reviewer/Traveler)
```

### B. Alur Pengajuan & Verifikasi Owner (UC-11 s.d. UC-13)
```
User -> POST /api/v1/owner-claims (Klaim destinasi existing atau ajukan destinasi baru + bukti dokumen)
  -> Status: pending (Dokumen hanya bisa diakses oleh Admin)
  -> Admin -> GET /api/v1/admin/owner-claims -> PATCH /api/v1/admin/owner-claims/:id (approve / reject + catatan)
  -> Jika approved:
     - Role User naik menjadi "owner" (jika masih "user")
     - Destinasi terkait ditautkan ke owner_id (atau destinasi baru dibuat & disetujui)
  -> Owner -> PUT /api/v1/owner/destinations/:id & PATCH /api/v1/owner/destinations/:id/condition
     - Sistem memvalidasi ownership (destination.owner_id == current_user.id); jika bukan miliknya -> 403 Forbidden.
```
