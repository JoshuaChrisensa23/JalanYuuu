# JalanYuuu Backend (`BE-JalanYuu`)

REST API backend untuk aplikasi pariwisata berbasis peta interaktif **JalanYuuu** (*Explore Anywhere, Easily*).

## Tech Stack

- **Bahasa:** Go `1.27.5`
- **Web Framework:** Gin (`github.com/gin-gonic/gin`)
- **Database Relasional:** PostgreSQL via GORM (`gorm.io/gorm`, `gorm.io/driver/postgres`)
- **Database Dokumen/Galeri:** MongoDB (`go.mongodb.org/mongo-driver/v2`)
- **Autentikasi:** JWT (`github.com/golang-jwt/jwt/v5`) & `golang.org/x/crypto`
- **Dokumentasi API:** Swagger (`swaggo/gin-swagger`, `swaggo/swag`)
- **Konfigurasi:** `github.com/joho/godotenv`

## Arsitektur Dual-Database

- **PostgreSQL:** Menyimpan data relasional inti (pengguna, peran RBAC, progres 5 Level, destinasi, kategori, ulasan, simpanan destinasi, riwayat perjalanan, klaim Owner, dan laporan moderasi).
- **MongoDB:** Menyimpan koleksi foto **Gallery Wisata** (foto resmi Owner dan foto ulasan kontributor). Jika MongoDB belum terjangkau saat startup, server tetap berjalan dengan peringatan dan endpoint galeri akan mengembalikan `503` hingga MongoDB siap.

## Prasyarat

- **Go** `1.27+`
- **Docker & Docker Compose** untuk menjalankan PostgreSQL & MongoDB dari `../JalanYuu-Server`

## Menjalankan Secara Lokal

1. **Nyalakan PostgreSQL & MongoDB:**
   Dari direktori `JalanYuu-Server`:
   ```powershell
   docker compose up -d
   ```

2. **Salin file environment:**
   Di direktori `BE-JalanYuu`:
   ```powershell
   Copy-Item .env.example .env
   ```
   Pastikan port, user, password, dan nama database cocok dengan konfigurasi di `JalanYuu-Server/.env`.

3. **Unduh dependencies & jalankan server:**
   ```powershell
   go mod download
   go run ./cmd/server
   ```
   Server berjalan di `http://localhost:8080`.

## Build & Pengujian

```powershell
# Build binary
go build -o bin/server.exe ./cmd/server

# Jalankan seluruh unit test
go test ./...
```

## Dokumentasi API & Health Check

- **Health Check:** `GET http://localhost:8080/health`
- **Swagger UI:** `http://localhost:8080/swagger/index.html`
- **Base Path API:** `/api/v1`

### Ringkasan Grup Endpoint

| Akses | Prefix / Endpoint | Keterangan |
| --- | --- | --- |
| **Public / Guest** | `/api/v1/auth/*`, `/categories`, `/maps/nearby`, `/destinations`, `/destinations/top-rating`, `/destinations/recommendations`, `/destinations/:id`, `/destinations/:id/gallery` | Registrasi, login, eksplorasi peta, pencarian, Top 5, Top 10, detail, & galeri |
| **User (JWT)** | `/auth/me`, `/auth/preferences`, `/saved-destinations`, `/destinations/:id/reviews`, `/destinations/:id/gallery`, `/trips/*`, `/reports`, `/owner-claims`, `PATCH /destinations/:id/condition` | Profil, simpan destinasi, ulasan/foto, perjalanan, laporan, klaim Owner, & update kondisi (Owner/Guider+) |
| **Owner / Admin** | `/api/v1/owner/*` | Tambah/ubah destinasi milik Owner dan balas ulasan |
| **Admin** | `/api/v1/admin/*` | Verifikasi klaim Owner, status destinasi, moderasi laporan, & kelola kategori |

## Variabel Lingkungan (`.env`)

| Variabel | Default (`.env.example`) | Keterangan |
| --- | --- | --- |
| `APP_PORT` | `8080` | Port HTTP server |
| `APP_ENV` | `development` | Mode aplikasi |
| `JWT_SECRET` | `change-this-in-production-min-32-chars` | Secret penandatangan JWT (minimal 32 karakter di production) |
| `JWT_EXPIRY_HOURS` | `24` | Masa berlaku token JWT (jam) |
| `POSTGRES_HOST` | `localhost` | Host PostgreSQL |
| `POSTGRES_PORT` | `5772` | Port PostgreSQL |
| `POSTGRES_USER` | `jalanyuu_admin` | Username PostgreSQL |
| `POSTGRES_PASSWORD` | `jalanyuu_secret` | Password PostgreSQL |
| `POSTGRES_DB` | `jalanyuupgdb` | Nama database PostgreSQL |
| `POSTGRES_SSLMODE` | `disable` | Mode SSL PostgreSQL |
| `MONGO_HOST` | `localhost` | Host MongoDB |
| `MONGO_PORT` | `5771` | Port MongoDB |
| `MONGO_USER` | `jalanyuu_admin` | Username MongoDB |
| `MONGO_PASSWORD` | `jalanyuu_secret` | Password MongoDB |
| `MONGO_DB` | `jalanyuumdb` | Nama database MongoDB |
| `SEED_ADMIN_EMAIL` | `admin@jalanyuu.id` | Email akun Admin awal (opsional) |
| `SEED_ADMIN_PASSWORD` | `AdminJalanYuu!2026` | Password akun Admin awal (opsional) |

## Struktur Proyek

```text
BE-JalanYuu/
├── cmd/server/          # Entry point aplikasi & registrasi route Gin + Swagger
├── docs/                # File hasil generate Swagger
├── internal/
│   ├── config/          # Loader konfigurasi .env
│   ├── database/        # Koneksi PostgreSQL (GORM) & MongoDB
│   ├── handlers/        # HTTP handler (auth, destination, activity, owner, admin)
│   ├── middleware/      # JWT auth, optional auth, & RBAC role check
│   ├── models/          # Model domain & peran pengguna
│   ├── services/        # Logika bisnis (termasuk sistem 5 Level)
│   └── utils/           # Helper geo, JWT, & response JSON
├── FLOW.md              # Dokumentasi alur sistem
├── go.mod
└── .env.example
```
