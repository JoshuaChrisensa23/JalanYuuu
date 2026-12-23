"use client";

import Link from "next/link";
import { IconRefresh, IconWifiOff } from "@tabler/icons-react";

export default function OfflinePage() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-[var(--bg-canvas)] px-4">
      <div className="w-full max-w-md rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-8 text-center shadow-2xl space-y-4">
        <div className="mx-auto flex h-14 w-14 items-center justify-center rounded-2xl bg-[#F75726]/15 text-[#F75726]">
          <IconWifiOff size={28} />
        </div>
        <h1 className="text-xl font-extrabold">Anda Sedang Offline</h1>
        <p className="text-sm text-[var(--text-secondary)]">
          Koneksi internet terputus. Periksa jaringan Anda lalu muat ulang untuk
          melihat Live Time Maps dan rekomendasi terbaru.
        </p>
        <div className="flex flex-col sm:flex-row gap-2.5 pt-2 justify-center">
          <button
            type="button"
            onClick={() => window.location.reload()}
            className="inline-flex items-center justify-center gap-1.5 rounded-xl bg-[#F75726] px-5 py-2.5 text-sm font-bold text-white cursor-pointer"
          >
            <IconRefresh size={16} />
            Coba Lagi
          </button>
          <Link
            href="/"
            className="inline-flex items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-5 py-2.5 text-sm font-bold"
          >
            Beranda
          </Link>
        </div>
      </div>
    </div>
  );
}
