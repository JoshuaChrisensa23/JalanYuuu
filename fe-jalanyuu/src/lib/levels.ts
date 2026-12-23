import type { LevelName, LevelNumber, User } from "./types";

export interface LevelInfo {
  level: LevelNumber;
  name: LevelName;
  requirement: string;
  benefit: string;
}

export const LEVELS_META: LevelInfo[] = [
  {
    level: 1,
    name: "NewBee",
    requirement: "Akun baru (< 45 destinasi tersimpan)",
    benefit: "Akses peta langsung, simpan destinasi, dan rekomendasi dasar",
  },
  {
    level: 2,
    name: "Looker",
    requirement: "Simpan 45+ destinasi",
    benefit: "Membuka fitur pengelompokan daftar simpan menjadi Folder pilihan",
  },
  {
    level: 3,
    name: "Reviewer",
    requirement: "Tulis 30+ ulasan destinasi",
    benefit: "Lencana Reviewer, foto diprioritaskan di Gallery Wisata, bobot rekomendasi lebih tinggi",
  },
  {
    level: 4,
    name: "Guider",
    requirement: "Lebih dari 20 perjalanan (>= 15 km/perjalanan)",
    benefit: "Lencana Guider, buat rute publik, dan dapat menandai kondisi lapangan terkini",
  },
  {
    level: 5,
    name: "Traveler",
    requirement: "15+ perjalanan (>= 40 km) DAN 50+ ulasan",
    benefit: "Pengaruh tertinggi pada Top 5/Top 10, akses awal fitur baru, prioritas ajuan tempat",
  },
];

export function evaluateUserLevel(user: Partial<User>): {
  level: LevelNumber;
  name: LevelName;
} {
  const saved = user.saved_count ?? 0;
  const reviews = user.review_count ?? 0;
  const trips15 = user.trips_15km_count ?? 0;
  const trips40 = user.trips_40km_count ?? 0;

  if (trips40 >= 15 && reviews >= 50) return { level: 5, name: "Traveler" };
  if (trips15 >= 21) return { level: 4, name: "Guider" };
  if (reviews >= 30) return { level: 3, name: "Reviewer" };
  if (saved >= 45) return { level: 2, name: "Looker" };
  return { level: 1, name: "NewBee" };
}
