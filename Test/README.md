# Folder Test — JalanYuuu

Folder ini berisi daftar akun uji untuk seluruh **5 Level Pengguna** dan **4 Role (RBAC)** serta skrip *autotest* otomatis.

## Daftar Akun Uji ([accounts.json](accounts.json))

| ID | Role | Level | Email | Password |
| :--- | :--- | :--- | :--- | :--- |
| Guest | `guest` | - | *(Tanpa Login)* | - |
| `acc-lv1-newbee` | `user` | 1 (`NewBee`) | `newbee@jalanyuuu.id` | `Password123!` |
| `acc-lv2-looker` | `user` | 2 (`Looker`) | `looker@jalanyuuu.id` | `Password123!` |
| `acc-lv3-reviewer` | `user` | 3 (`Reviewer`) | `reviewer@jalanyuuu.id` | `Password123!` |
| `acc-lv4-guider` | `user` | 4 (`Guider`) | `guider@jalanyuuu.id` | `Password123!` |
| `acc-lv5-traveler` | `user` | 5 (`Traveler`) | `traveler@jalanyuuu.id` | `Password123!` |
| `acc-role-owner` | `owner` | 3 (`Reviewer`) | `owner@jalanyuuu.id` | `Password123!` |
| `acc-role-admin` | `admin` | 5 (`Traveler`) | `admin@jalanyuu.id` | `AdminJalanYuu!2026` |

## Cara Menjalankan Autotest

```powershell
# Jalankan autotest (validasi akun, level PRD, aset FE/PWA/MapLibre, + uji live FE/BE jika aktif)
node --test E:\Project\JalanYuu\Test\run-autotest.mjs

# (Opsional) Seed akun uji ke Backend API yang sedang berjalan
node E:\Project\JalanYuu\Test\seed-accounts.mjs
```
