import type { MetadataRoute } from "next";

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: "JalanYuuu — Explore Anywhere, Easily",
    short_name: "JalanYuuu",
    description:
      "Aplikasi pariwisata berbasis peta interaktif dengan Live Time Maps, Gallery Wisata, Top 5 Rating, dan Top 10 Rekomendasi.",
    start_url: "/",
    scope: "/",
    display: "standalone",
    orientation: "portrait-primary",
    background_color: "#000452",
    theme_color: "#F75726",
    lang: "id",
    categories: ["travel", "navigation", "lifestyle"],
    icons: [
      {
        src: "/icons/icon.svg",
        sizes: "any",
        type: "image/svg+xml",
        purpose: "any",
      },
      {
        src: "/icons/icon-maskable.svg",
        sizes: "any",
        type: "image/svg+xml",
        purpose: "maskable",
      },
    ],
    shortcuts: [
      {
        name: "Jelajah Peta",
        short_name: "Jelajah",
        url: "/",
      },
      {
        name: "Destinasi Tersimpan",
        short_name: "Simpan",
        url: "/saved",
      },
      {
        name: "Riwayat Perjalanan",
        short_name: "Perjalanan",
        url: "/trips",
      },
    ],
  };
}
