# Product Requirements Document (PRD): JalanYuuu

**Tagline:** Explore Anywhere, Easily  
**Versi:** 1.0  
**Tanggal:** 16 Desember 2026  
**Status:** Draft Final Siap Pengembangan

## 1. Ringkasan Eksekutif & Konsep Produk

**JalanYuuu** adalah aplikasi pariwisata berbasis peta interaktif yang membantu wisatawan menemukan destinasi terbaik secara cepat sesuai lokasi terkini, keinginan pribadi, dan ulasan pengunjung lain.

### 1.1 Masalah yang Diselesaikan
Wisatawan sering kesulitan memilih destinasi di sekitar mereka karena informasi tersebar di banyak tempat, ulasan tidak tersaring dengan baik, serta kondisi lapangan (jarak tempuh, jam buka, dan situasi terkini) tidak terlihat langsung dalam satu tampilan peta.

### 1.2 Nilai Utama Produk
JalanYuuu menggabungkan **Peta Langsung (Live Time Maps)**, galeri foto destinasi (**Gallery Wisata**), serta daftar **Top 5 Rating** dan **Top 10 Rekomendasi** yang disesuaikan. Pengguna dapat langsung mengetahui ke mana harus pergi, berapa jarak dan kondisi tempatnya, serta alasan mengapa destinasi tersebut layak dikunjungi.

### 1.3 Target Pengguna
- **Wisatawan (Individu, Pelancong Mandiri, Keluarga):** Mencari rekomendasi destinasi spontan maupun terencana di sekitar lokasi mereka.
- **Pengelana & Pemberi Ulasan Aktif:** Pengguna yang gemar menulis ulasan, mencatat riwayat perjalanan jarak jauh, dan naik tingkat melalui sistem 5 level.
- **Pemilik / Pengelola Destinasi (Owner):** Pengelola tempat wisata atau kuliner yang ingin mendaftarkan destinasi serta memperbarui informasi operasional dan kondisi lapangan secara akurat.

## 2. Cakupan MVP & Tahapan Pengembangan

Untuk mempercepat peluncuran dan uji coba ke pengguna, fitur dibagi menjadi **Fase 1 (MVP)** untuk fungsi utama berbasis peta dan **Fase 2 (Pengembangan Lanjutan)** untuk penyesuaian yang lebih cerdas dan pembaruan kondisi secara langsung.

| Fitur | Cakupan Fase 1 (MVP) | Pengembangan Fase 2 |
| --- | --- | --- |
| **Live Time Maps** | Peta interaktif yang otomatis terpusat ke lokasi pengguna dalam radius tertentu | Pemantauan pergerakan pengguna secara langsung dan pengelompokan ikon otomatis saat peta diperbesar atau diperkecil |
| **Icon Lokasi Disesuaikan** | Penanda atau ikon berbeda untuk setiap kategori (Alam, Kuliner, Budaya, Keluarga, Spot Foto) | Penanda visual tambahan untuk status buka/tutup, tempat populer, atau promo |
| **Top 5 Rating** | Daftar **Top 5** destinasi dengan penilaian tertinggi di area sekitar pengguna | **Top 5** per kategori pilihan (Alam, Kuliner, Budaya, Keluarga, Tempat Tersembunyi) |
| **Estimasi Lokasi & Kondisi** | Jarak tempuh, perkiraan waktu perjalanan, dan jam operasional standar | Kondisi terkini di lapangan (cuaca lokal, tingkat keramaian, dan kepadatan pengunjung) |
| **Gallery Wisata** | Kumpulan foto resmi dari pengelola dan foto pilihan untuk setiap destinasi | Kumpulan foto kiriman pengunjung dan tampilan tur virtual 360 derajat |
| **Top 10 Rekomendasi** | Rekomendasi berdasarkan pilihan minat, nilai ulasan, dan kedekatan jarak | Rekomendasi yang menyesuaikan otomatis dari riwayat perjalanan dan isi ulasan pengguna |
| **Pencarian Terupdate** | Kolom pencarian dengan saran otomatis serta penyaring kategori, jarak, dan penilaian | Pencarian menggunakan kalimat sehari-hari (misal: *"tempat santai sore ramah anak"*) |

## 3. Pembagian Peran (RBAC) & Sistem Level Pengguna

### 3.1 Matriks Peran Pengguna

| Peran | Cara Mendapatkan Peran | Hak Akses & Batasan |
| --- | --- | --- |
| **Guest (Tamu)** | Tanpa masuk akun | Melihat Live Time Maps, Pencarian Terupdate, Top 5 Rating, Detail & Gallery Wisata, serta Estimasi Lokasi & Kondisi |
| **User (NewBee – Traveler)** | Mendaftar akun | Semua akses Tamu, ditambah menyimpan destinasi favorit, menulis ulasan dan mengunggah foto, mencatat riwayat perjalanan, mendapatkan Top 10 Rekomendasi yang disesuaikan, serta mengikuti sistem 5 Level |
| **Owner (Pemilik Destinasi)** | Mengajukan klaim atau pendaftaran dengan **bukti kepemilikan destinasi** dan disetujui oleh **Admin** | Menambahkan destinasi baru miliknya, memperbarui dan mengonfirmasi informasi khusus destinasi yang dimilikinya (jam buka, kondisi terkini, harga tiket, foto resmi Gallery Wisata), serta membalas ulasan di destinasinya. **Batasan:** tidak dapat mengubah data destinasi milik Owner lain |
| **Admin** | Akun pengelola internal | Memeriksa dan menyetujui bukti kepemilikan **Owner**, menyetujui destinasi baru, meninjau laporan ulasan atau foto, serta mengelola kategori dan ikon lokasi |

### 3.2 Sistem 5 Level Pengguna

Penilaian level berjalan otomatis berdasarkan capaian tertinggi yang memenuhi syarat, sehingga pengguna tidak harus melewati setiap level secara berurutan.

| Level | Nama Level | Syarat Kualifikasi | Keuntungan & Dampak di Aplikasi |
| --- | --- | --- | --- |
| **1 (Dasar)** | **NewBee** | Akun baru, menyimpan kurang dari 45 destinasi (belum memiliki ulasan dan riwayat perjalanan) | Akses fitur inti: peta, simpan destinasi, dan rekomendasi dasar |
| **2** | **Looker** | Menyimpan 45 atau lebih destinasi (tanpa ulasan dan tanpa riwayat perjalanan) | Membuka fitur pengelompokan daftar simpan menjadi folder pilihan |
| **3** | **Reviewer** | Memiliki 30 atau lebih **Ulasan Destinasi** | Lencana **Reviewer**, foto ulasan diprioritaskan tampil di Gallery Wisata, dan ulasan memiliki pengaruh lebih besar pada rekomendasi |
| **4** | **Guider** | Memiliki lebih dari 20 **Riwayat Perjalanan** dengan jarak minimal 15 km per perjalanan | Lencana **Guider**, dapat membuat daftar rute perjalanan publik dan menandai kondisi lapangan terkini |
| **5 (Tertinggi)** | **Traveler** | Memiliki minimal 15 **Perjalanan** (+40 km) **dan** minimal 50 **Ulasan Destinasi** | Lencana **Traveler**, pengaruh tertinggi pada penilaian Top 5/Top 10, akses lebih awal untuk fitur baru, serta prioritas pengajuan tempat baru |

### 3.3 Mekanisme Pembuktian Kepemilikan Peran Owner
1. **Pengajuan Bukti:** Pengguna memilih destinasi yang sudah ada untuk diklaim atau mendaftarkan destinasi baru, lalu mengunggah dokumen bukti kepemilikan (seperti izin usaha, surat keterangan pengelola wisata, surat kuasa resmi, atau foto lokasi beserta titik lokasi aktif).
2. **Pemeriksaan oleh Admin:** Dokumen bukti disimpan secara aman dan rahasia hingga ditinjau oleh Admin.
3. **Aktivasi Akses Owner:** Jika bukti dinyatakan sah dan disetujui, akun pengguna mendapatkan peran **Owner** yang hanya berlaku untuk mengelola destinasi miliknya sendiri.

## 4. Daftar Kebutuhan & Alur Penggunaan (Use Case)

### 4.1 Daftar Skenario Penggunaan Utama

| Kode | Nama Skenario | Pengguna | Penjelasan Singkat |
| --- | --- | --- | --- |
| **UC-01** | Pendaftaran & Profil | User | Mendaftar, masuk akun, serta melihat status level dan target menuju level berikutnya |
| **UC-02** | Jelajah Live Time Maps | Guest, User | Mengaktifkan lokasi pengguna dan menampilkan pin destinasi dengan **Icon Lokasi Disesuaikan** |
| **UC-03** | Pencarian Terupdate & Penyaring | Guest, User | Mencari destinasi berdasarkan kata kunci, kategori, jarak maksimal, dan penilaian minimal |
| **UC-04** | Lihat Top 5 & Top 10 | Guest, User | Melihat daftar **Top 5 Rating** di area sekitar dan **Top 10 Rekomendasi Tersesuaikan** |
| **UC-05** | Cek Detail, Galeri & Kondisi | Guest, User | Melihat **Gallery Wisata**, ulasan pengunjung, serta **Estimasi Lokasi & Kondisi** |
| **UC-06** | Simpan Destinasi | User | Menyimpan destinasi ke daftar pribadi (dihitung untuk progres **NewBee** ke **Looker**) |
| **UC-07** | Tulis Ulasan & Unggah Foto | User | Memberi nilai, menulis ulasan, dan mengunggah foto wisata (dihitung untuk progres **Reviewer**) |
| **UC-08** | Mulai & Catat Perjalanan | User | Memulai perjalanan menuju destinasi dan mencatat jarak tempuh saat tiba (progres **Guider** / **Traveler**) |
| **UC-09** | Pembaruan Level Otomatis | Sistem | Menghitung ulang jumlah simpanan, ulasan, dan riwayat perjalanan setiap ada aktivitas baru |
| **UC-10** | Pengelolaan & Moderasi | Admin | Mengelola daftar destinasi, mengatur ikon kategori, dan meninjau laporan ulasan atau foto |
| **UC-11** | Pengajuan Peran Owner | User | Mengajukan klaim atau pendaftaran destinasi dengan melampirkan bukti kepemilikan |
| **UC-12** | Verifikasi Bukti Owner | Admin | Memeriksa kelengkapan bukti kepemilikan dan menyetujui atau menolak pengajuan Owner |
| **UC-13** | Tambah & Konfirmasi Data Destinasi | Owner | Menambahkan destinasi baru atau memperbarui dan mengonfirmasi info terkini destinasi miliknya |

### 4.2 Penjelasan Fitur Utama
- **Live Time Maps & Icon Lokasi Disesuaikan:** Peta interaktif yang memusatkan tampilan ke posisi pengguna dan membedakan setiap jenis tempat wisata dengan ikon khusus agar mudah dikenali sekilas.
- **Top 5 Rating & Top 10 Rekomendasi:** **Top 5 Rating** menampilkan 5 tempat dengan nilai terbaik di sekitar pengguna (dapat disaring ke kategori Alam, Kuliner, Budaya, Keluarga, dan Spot Foto). **Top 10 Rekomendasi** mengurutkan 10 tempat paling cocok berdasarkan minat pengguna, jarak terdekat, dan kualitas ulasan.
- **Estimasi Lokasi & Kondisi:** Menampilkan perkiraan jarak, waktu tempuh perjalanan, jam buka, serta kondisi terkini yang dikonfirmasi oleh Owner atau Guider.
- **Gallery Wisata:** Menampilkan foto-foto terbaik destinasi dengan urutan prioritas dari foto resmi Owner, foto kontributor level tinggi, hingga foto pengunjung lainnya.
- **Pencarian Terupdate:** Memudahkan pengguna menemukan destinasi terbaru dengan penyaring kategori, jarak, rating, dan status buka saat ini.

## 5. Alur Pengguna & Diagram Aktivitas

### 5.1 Alur Pengguna Utama (Eksplorasi hingga Naik Level)

```mermaid
flowchart TD
    A["Buka Aplikasi JalanYuuu"] --> B{"Izin Lokasi Aktif?"}
    B -- "Ya" --> C["Tampilkan Live Time Maps di Posisi Pengguna"]
    B -- "Tidak" --> D["Tampilkan Peta Area Awal + Pilih Kota"]
    C --> E["Lihat Ikon Lokasi, Top 5 Rating & Top 10 Rekomendasi"]
    D --> E
    E --> F{"Pilih Aktivitas"}
    F -- "Cari / Saring" --> G["Gunakan Pencarian Terupdate"]
    F -- "Pilih Destinasi" --> H["Buka Detail: Gallery Wisata + Estimasi Lokasi & Kondisi"]
    G --> H
    H --> I{"Sudah Masuk Akun?"}
    I -- "Belum" --> J["Mode Tamu: Lihat Informasi & Arah Peta"]
    I -- "Sudah" --> K{"Pilih Aksi Pengguna"}
    K -- "Simpan Destinasi" --> L["Masuk Daftar Simpan (Progres Looker)"]
    K -- "Berangkat ke Lokasi" --> M["Catat Perjalanan & Jarak Tempuh"]
    M --> N["Tiba di Lokasi: Simpan Riwayat Perjalanan"]
    N --> O["Tulis Ulasan & Unggah Foto ke Galeri"]
    L --> P["Sistem Menghitung Ulang Level Pengguna"]
    O --> P
```

### 5.2 Diagram Aktivitas (Verifikasi & Pengelolaan Destinasi Owner)

```mermaid
flowchart TD
    A["Pengguna Terdaftar Ajukan Peran Owner"] --> B["Pilih Klaim Destinasi atau Daftar Baru"]
    B --> C["Unggah Dokumen Bukti Kepemilikan"]
    C --> D["Status Pengajuan: Menunggu Pemeriksaan"]
    D --> E{"Admin Memeriksa Bukti"}
    E -- "Ditolak" --> F["Pengajuan Ditolak + Alasan Penolakan"]
    E -- "Disetujui" --> G["Peran Owner Aktif untuk Destinasi Terkait"]
    G --> H["Owner Tambah atau Konfirmasi Pembaruan Data"]
    H --> I{"Pemeriksaan Hak Kepemilikan"}
    I -- "Sesuai Miliknya" --> J["Data & Kondisi Destinasi Resmi Diperbarui"]
    I -- "Bukan Miliknya" --> K["Perubahan Ditolak oleh Sistem"]
```

## 6. Standar Kualitas Layanan & Keamanan Produk

- **Privasi & Keamanan Akses:** Dokumen bukti kepemilikan Owner bersifat rahasia dan hanya dapat dilihat oleh Admin. Setiap Owner hanya bisa mengubah data destinasi yang memang terdaftar atas namanya.
- **Kecepatan & Kenyamanan Penggunaan:** Peta, galeri foto, dan hasil pencarian dirancang agar tampil ringan dan cepat diakses baik melalui ponsel maupun komputer.
- **Keakuratan Informasi:** Setiap pembaruan data oleh Owner mencantumkan waktu konfirmasi terakhir agar wisatawan yakin informasi jam buka dan kondisi tempat masih relevan.

## 7. Ukuran Keberhasilan Produk

- **Tingkat Penggunaan Peta & Rekomendasi:** Seberapa sering pengguna membuka detail destinasi dan memulai perjalanan dari daftar Top 5 Rating atau Top 10 Rekomendasi.
- **Pertumbuhan Komunitas Aktif:** Jumlah pengguna yang meningkat levelnya dari **NewBee** ke **Looker**, **Reviewer**, **Guider**, hingga **Traveler**.
- **Keterlibatan Pengelola Destinasi:** Jumlah destinasi yang berhasil diklaim dan diperbarui kondisinya secara rutin oleh **Owner** terverifikasi.