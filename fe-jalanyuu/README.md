# JalanYuuu Frontend (`fe-jalanyuu`)

Aplikasi web & PWA pariwisata berbasis peta interaktif untuk **JalanYuuu** (*Explore Anywhere, Easily*).

## Tech Stack

- **Framework:** Next.js `16.5.2` (App Router, React Compiler, Turbopack)
- **UI & Styling:** React `19.3.1`, TypeScript `^5`, Tailwind CSS `4.3.3`, `@base-ui/react`, `@tabler/icons-react`
- **Peta Interaktif:** MapLibre GL JS `6.22.0` (OpenFreeMap Light & Dark style)
- **PWA:** Web App Manifest (`src/app/manifest.ts`), Service Worker (`public/sw.js`), dan halaman `/offline`
- **Linter:** `oxlint`
- **Package Manager:** `pnpm` (`12.23.0`)

## Prasyarat

- **Node.js** v20+ (direkomendasikan v22 LTS)
- **pnpm** v12+ (`corepack enable` jika belum aktif)
- Backend API (`BE-JalanYuu`) berjalan di `http://localhost:8080` (atau sesuaikan `NEXT_PUBLIC_API_URL`)

## Menjalankan Secara Lokal

1. **Salin file environment:**
   ```powershell
   Copy-Item .env.example .env
   ```
   Sesuaikan nilai di `.env` bila perlu.

2. **Install dependencies:**
   ```powershell
   pnpm install
   ```

3. **Jalankan mode development:**
   ```powershell
   pnpm dev
   ```
   Buka [http://localhost:3000](http://localhost:3000) di browser.

## Skrip Tersedia

| Perintah | Deskripsi |
| --- | --- |
| `pnpm dev` | Menjalankan server development Next.js |
| `pnpm build` | Build aplikasi untuk production |
| `pnpm start` | Menjalankan hasil build production |
| `pnpm lint` | Menjalankan pengecekan kode dengan `oxlint` |

## Variabel Lingkungan (`.env`)

| Variabel | Default | Keterangan |
| --- | --- | --- |
| `NEXT_PUBLIC_API_URL` | `http://localhost:8080/api/v1` | Base URL API backend JalanYuuu |
| `NEXT_PUBLIC_APP_URL` | `http://localhost:3000` | URL publik aplikasi frontend |
| `NEXT_PUBLIC_APP_NAME` | `JalanYuuu` | Nama aplikasi |
| `NEXT_PUBLIC_MAP_LIGHT_STYLE` | `https://tiles.openfreemap.org/styles/positron` | Style MapLibre mode terang |
| `NEXT_PUBLIC_MAP_DARK_STYLE` | `https://tiles.openfreemap.org/styles/fiord` | Style MapLibre mode gelap |
| `PORT` | `3000` | Port server frontend |

## Menjalankan dengan Docker

Repositori ini dilengkapi `Dockerfile` multi-stage berbasis Next.js `standalone`:

```powershell
docker build -t jalanyuu-fe .
docker run -p 3000:3000 --env-file .env jalanyuu-fe
```

## Struktur Proyek

```text
src/
├── app/
│   ├── page.tsx                  # Halaman utama (Live Time Maps, Top 5 & Top 10)
│   ├── destinations/[id]/        # Detail destinasi, Gallery Wisata, ulasan & kondisi
│   ├── saved/                    # Daftar destinasi tersimpan
│   ├── trips/                    # Riwayat & pencatatan perjalanan
│   ├── profile/                  # Profil pengguna & progres 5 Level
│   ├── auth/                     # Login & Register
│   ├── owner/                    # Klaim kepemilikan & dashboard Owner
│   ├── admin/                    # Panel moderasi & verifikasi Admin
│   ├── offline/                  # Halaman fallback offline PWA
│   └── manifest.ts               # Konfigurasi Web App Manifest
├── components/
│   ├── destinations/             # CategoryChipBar, DestinationCard
│   ├── layout/                   # AppShell & navigasi
│   ├── map/                      # LiveTimeMap (MapLibre GL JS)
│   ├── providers/                # AppProviders (auth/theme/state)
│   └── pwa/                      # Registrasi Service Worker
└── lib/                          # API client, tipe data, kategori, level, mock-data
```
