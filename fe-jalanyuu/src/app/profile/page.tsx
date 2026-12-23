"use client";

import React from "react";
import Link from "next/link";
import {
  IconAward,
  IconBuildingStore,
  IconCheck,
  IconLogout,
  IconShieldCheck,
} from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { DummyAccountDropdown } from "@/components/auth/DummyAccountDropdown";
import { useApp } from "@/components/providers/AppProviders";
import { DEFAULT_CATEGORIES } from "@/lib/categories";
import { LEVELS_META } from "@/lib/levels";

export default function ProfilePage() {
  const { user, logout, preferences, updatePreferences } = useApp();

  const togglePref = (slug: string) => {
    const next = preferences.includes(slug)
      ? preferences.filter((s) => s !== slug)
      : [...preferences, slug];
    updatePreferences(next);
  };

  if (!user) {
    return (
      <AppShell>
        <div className="mx-auto max-w-md px-4 py-16 text-center space-y-4">
          <h1 className="text-2xl font-extrabold">Mode Tamu (Guest)</h1>
          <p className="text-sm text-[var(--text-secondary)]">
            Masuk atau daftar akun untuk menyimpan destinasi, mencatat perjalanan, menulis ulasan, dan naik melalui sistem 5 Level JalanYuuu.
          </p>
          <div className="flex flex-col items-center gap-3 pt-2">
            <DummyAccountDropdown />
            <div className="flex justify-center gap-3">
            <Link
              href="/auth/login"
              className="rounded-xl bg-[#F75726] px-5 py-2.5 text-sm font-bold text-white"
            >
              Masuk Akun
            </Link>
            <Link
              href="/auth/register"
              className="rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-5 py-2.5 text-sm font-bold"
            >
              Daftar
            </Link>
            </div>
          </div>
        </div>
      </AppShell>
    );
  }

  return (
    <AppShell>
      <div className="mx-auto max-w-5xl px-4 py-6 md:px-6 space-y-6">
        {/* Header Profil & Level Aktif */}
        <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6 flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            <div className="flex h-16 w-16 items-center justify-center rounded-2xl bg-[#F75726] text-2xl font-black text-white">
              {user.name.charAt(0)}
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h1 className="text-xl font-extrabold">{user.name}</h1>
                <span className="rounded-lg bg-[#FFFC2E] px-2.5 py-0.5 text-xs font-extrabold text-[#000452]">
                  Level {user.level}: {user.level_name}
                </span>
              </div>
              <p className="text-xs text-[var(--text-secondary)] mt-0.5">
                {user.email} • Peran: <strong className="uppercase">{user.role}</strong>
              </p>
            </div>
          </div>

          <div className="flex flex-wrap items-center gap-2">
            <DummyAccountDropdown />
            <button
              type="button"
              onClick={logout}
              className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] px-3 py-2 text-xs font-bold text-[#F75726] cursor-pointer"
            >
              <IconLogout size={15} /> Keluar
            </button>
          </div>
        </div>

        {/* Preferensi Minat Top 10 */}
        <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6">
          <h2 className="text-base font-extrabold">
            Preferensi Minat (Top 10 Rekomendasi)
          </h2>
          <p className="text-xs text-[var(--text-secondary)] mt-0.5">
            Pilih kategori favorit agar daftar Top 10 Rekomendasi lebih akurat.
          </p>
          <div className="mt-4 flex flex-wrap gap-2">
            {DEFAULT_CATEGORIES.map((cat) => {
              const active = preferences.includes(cat.slug);
              return (
                <button
                  key={cat.slug}
                  type="button"
                  onClick={() => togglePref(cat.slug)}
                  style={
                    active
                      ? { backgroundColor: cat.color, borderColor: cat.color, color: "#FFFFFF" }
                      : undefined
                  }
                  className={`flex items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold border cursor-pointer ${
                    active
                      ? ""
                      : "bg-[var(--bg-elevated)] border-[var(--border-subtle)]"
                  }`}
                >
                  {active && <IconCheck size={14} />}
                  {cat.name}
                </button>
              );
            })}
          </div>
        </div>

        {/* Sistem 5 Level */}
        <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6">
          <h2 className="flex items-center gap-2 text-base font-extrabold">
            <IconAward size={20} className="text-[#F75726]" />
            Sistem 5 Level JalanYuuu
          </h2>
          <div className="mt-4 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-5 gap-3">
            {LEVELS_META.map((lvl) => {
              const reached = user.level >= lvl.level;
              const current = user.level === lvl.level;
              return (
                <div
                  key={lvl.level}
                  className={`rounded-2xl border p-4 ${
                    current
                      ? "border-[#F75726] bg-[#F75726]/10"
                      : reached
                      ? "border-emerald-500/40 bg-[var(--bg-elevated)]"
                      : "border-[var(--border-subtle)] bg-[var(--bg-elevated)] opacity-75"
                  }`}
                >
                  <span className="inline-block rounded-md bg-[#FFFC2E] px-2 py-0.5 text-[10px] font-extrabold text-[#000452]">
                    Lv.{lvl.level} {lvl.name}
                  </span>
                  <p className="mt-2 text-xs font-bold">{lvl.requirement}</p>
                  <p className="mt-1 text-[11px] text-[var(--text-secondary)]">
                    {lvl.benefit}
                  </p>
                </div>
              );
            })}
          </div>
        </div>

        {/* Portal Owner & Admin Shortcuts */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <Link
            href="/owner/claim"
            className="flex items-center gap-3 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 hover:border-[#F75726]"
          >
            <IconBuildingStore size={24} className="text-[#F75726]" />
            <div>
              <h3 className="text-sm font-extrabold">Ajukan Peran Owner</h3>
              <p className="text-xs text-[var(--text-secondary)]">
                Klaim destinasi milik Anda atau daftarkan tempat wisata baru.
              </p>
            </div>
          </Link>

          <Link
            href={user.role === "admin" ? "/admin" : "/owner/dashboard"}
            className="flex items-center gap-3 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 hover:border-[#F75726]"
          >
            <IconShieldCheck size={24} className="text-[#F75726]" />
            <div>
              <h3 className="text-sm font-extrabold">
                {user.role === "admin" ? "Buka Admin Console" : "Portal Pengelola Owner"}
              </h3>
              <p className="text-xs text-[var(--text-secondary)]">
                {user.role === "admin"
                  ? "Verifikasi bukti Owner, moderasi laporan, dan kelola ikon kategori."
                  : "Kelola destinasi terverifikasi dan perbarui kondisi terkini."}
              </p>
            </div>
          </Link>
        </div>
      </div>
    </AppShell>
  );
}
