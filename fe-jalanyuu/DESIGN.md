# Frontend Design & Architecture — JalanYuuu (`fe-jalanyuu`)

> **Tagline:** Explore Anywhere, Easily  
> **Referensi:** [prd_jalanyuuu.md](../prd_jalanyuuu.md) • [FLOW.md](../BE-JalanYuu/FLOW.md)  
> **Stack:** Next.js 16.5.2 (App Router) • React 19 • Tailwind CSS v4 • Base UI (`@base-ui/react`) • Tabler Icons (`@tabler/icons-react`) • MapLibre GL JS (`maplibre-gl`)

---

## 1. Design Tokens & Tema

Konfigurasi tema berada pada [src/app/globals.css](src/app/globals.css) dan [src/app/layout.tsx](src/app/layout.tsx) dengan pengelolaan mode Light/Dark di [src/components/providers/AppProviders.tsx](src/components/providers/AppProviders.tsx).

| Token | Light Mode (`:root`) | Dark Mode (`.dark`) | Penggunaan |
| :--- | :--- | :--- | :--- |
| **Font Sans** | `Golos Text` (`400..900`) | `Golos Text` (`400..900`) | Seluruh tipografi UI |
| `--brand-primary` | `#F75726` | `#F75726` | CTA utama, tab aktif, halo pin terpilih, progress bar |
| `--brand-secondary` | `#FFFC2E` | `#FFFC2E` | Badge Top 5, rating bintang, lencana level (teks `#000452`) |
| `--bg-canvas` | `#EBECFF` | `#000452` | Latar belakang utama halaman |
| `--bg-surface` | `#FFFFFF` | `#070C6B` | Card destinasi, panel eksplorasi, bottom sheet, header |
| `--bg-elevated` | `#F5F6FF` | `#0E1582` | Modal, popover Base UI, input field, badge sekunder |
| `--text-primary` | `#000452` | `#EBECFF` | Judul, nama destinasi, metrik utama |
| `--text-secondary` | `#3D427A` | `#B2B7E8` | Alamat, jam operasional, keterangan sekunder |
| `--border-subtle` | `rgba(0, 4, 82, 0.12)` | `rgba(235, 236, 255, 0.14)` | Garis pemisah komponen |

> **Aturan Kontras:** `#FFFC2E` tidak digunakan sebagai warna teks di atas latar terang (`#EBECFF` / `#FFFFFF`), melainkan sebagai *fill badge/pill* dengan teks `#000452`.

---

## 2. Sistem Kategori Point Location

Didefinisikan di [src/lib/categories.ts](src/lib/categories.ts) dan dirender sebagai pin *teardrop* interaktif pada [src/components/map/LiveTimeMap.tsx](src/components/map/LiveTimeMap.tsx):

| Kategori | Slug (`icon_key`) | Warna Pin | Tabler Icon | Cakupan |
| :--- | :--- | :--- | :--- | :--- |
| **Alam** | `alam` (`pin-nature`) | `#10B981` | `IconTrees` | Pegunungan, pantai, danau, taman nasional |
| **Kuliner** | `kuliner` (`pin-food`) | `#F59E0B` | `IconToolsKitchen2` | Restoran, kafe, pusat kuliner khas |
| **Budaya** | `budaya` (`pin-culture`) | `#8B5CF6` | `IconBuildingBank` | Museum, situs sejarah, candi, kampung adat |
| **Keluarga** | `keluarga` (`pin-family`) | `#0EA5E9` | `IconUsersGroup` | Taman bermain, wisata ramah anak & keluarga |
| **Spot Foto** | `spot-foto` (`pin-camera`) | `#EC4899` | `IconCamera` | Gardu pandang, lokasi estetik, pemandangan ikonik |

### Visual State Pin MapLibre GL JS
- **Selected Pin:** Membesar (`46px`), border & *pulse halo* `#F75726`, dan menampilkan floating mini preview card.
- **Top 5 Rating:** Lencana bintang `#FFFC2E` (teks `#000452`) di sudut kanan atas pin.
- **Status Buka/Tutup:** Titik indikator di kiri bawah pin (`#22C55E` Buka, `#64748B` Tutup dengan `opacity: 0.72`).
- **Base Map Style:** Carto Positron (Light Mode) dan Carto Dark Matter (Dark Mode).

---

## 3. Arsitektur Responsif 3 Ukuran Layar

Diatur pada [src/components/layout/AppShell.tsx](src/components/layout/AppShell.tsx) dan [src/app/page.tsx](src/app/page.tsx):

| Breakpoint / Device | Navigasi | Layout Halaman Peta (`/`) | Grid Halaman Konten |
| :--- | :--- | :--- | :--- |
| **Mobile** (`< 768px`, ref `390px`) | Bottom Navigation Bar (`64px`, 4 tab) | Peta full-screen + Floating Search & Category Chips + Expandable Bottom Sheet | 1 kolom |
| **Tablet** (`768px–1023px`, ref `834px`) | Compact Left Icon Rail (`72px`) + Base UI `Tooltip` | Split View: Panel Kiri `360px` + Peta MapLibre di kanan | 2 kolom |
| **Desktop** (`>= 1024px`, ref `1440px`) | Top Bar (`64px`, Logo, Nav, Theme, Level Badge) | Split View: Panel Kiri `420px` + Peta MapLibre `calc(100% - 420px)` | 2–3 kolom / 5 kolom Level |

---

## 4. Peta Halaman, Alur & Komponen Base UI

```mermaid
flowchart TD
    Explore["/ (Live Time Maps, Top 5 & Top 10)"] --> Detail["/destinations/[id] (Gallery, Kondisi & Ulasan)"]
    Detail --> Saved["/saved (Simpan & Folder Looker+)"]
    Detail --> Trips["/trips (Catat Jarak & Riwayat)"]
    Detail --> Claim["/owner/claim (Ajuan Bukti Owner)"]
    Saved --> Profile["/profile (Sistem 5 Level & Preferensi)"]
    Trips --> Profile
    Profile --> Owner["/owner/dashboard (Kelola & Balas Ulasan)"]
    Profile --> Admin["/admin (Verifikasi, Moderasi & Kategori)"]
    Explore --> Auth["/auth/login & /auth/register"]
```

| Route | File | Fungsi Utama & Base UI |
| :--- | :--- | :--- |
| `/` | [src/app/page.tsx](src/app/page.tsx) | Live Time Maps, Pencarian Terupdate (`Popover` + `Switch`), Top 5 Rating, Top 10 Rekomendasi |
| `/destinations/[id]` | [src/app/destinations/[id]/page.tsx](src/app/destinations/[id]/page.tsx) | Gallery Wisata prioritas, Estimasi jarak/waktu, Kondisi terkini, Ulasan & Balasan Owner (`Dialog`) |
| `/saved` | [src/app/saved/page.tsx](src/app/saved/page.tsx) | Progres `NewBee -> Looker` (45 destinasi) & filter Folder |
| `/trips` | [src/app/trips/page.tsx](src/app/trips/page.tsx) | Tracker perjalanan aktif & progres `Guider` / `Traveler` |
| `/profile` | [src/app/profile/page.tsx](src/app/profile/page.tsx) | Status 5 Level, preferensi kategori Top 10, pintasan Owner/Admin |
| `/auth/login`, `/auth/register` | [login](src/app/auth/login/page.tsx), [register](src/app/auth/register/page.tsx) | Autentikasi JWT + mode demo fallback |
| `/owner/claim`, `/owner/dashboard` | [claim](src/app/owner/claim/page.tsx), [dashboard](src/app/owner/dashboard/page.tsx) | Pengajuan bukti rahasia Owner, konfirmasi kondisi terkini, balas ulasan |
| `/admin` | [src/app/admin/page.tsx](src/app/admin/page.tsx) | Verifikasi bukti Owner, moderasi laporan, daftar kategori & ikon (`Tabs`) |
