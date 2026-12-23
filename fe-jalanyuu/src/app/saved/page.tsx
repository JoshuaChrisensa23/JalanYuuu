"use client";

import React, { useMemo, useState } from "react";
import Link from "next/link";
import { IconFolder, IconLock, IconSparkles } from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { DestinationCard } from "@/components/destinations/DestinationCard";
import { useApp } from "@/components/providers/AppProviders";

export default function SavedPage() {
  const { user, saved } = useApp();
  const [activeFolder, setActiveFolder] = useState("Semua");

  const savedCount = user?.saved_count ?? saved.length;
  const isLookerPlus = (user?.level ?? 1) >= 2 || savedCount >= 45;
  const progressPct = Math.min(100, Math.round((savedCount / 45) * 100));

  const folders = useMemo(() => {
    const names = Array.from(new Set(saved.map((s) => s.folder_name || "Favorit")));
    return ["Semua", ...names];
  }, [saved]);

  const filtered = useMemo(() => {
    if (!isLookerPlus || activeFolder === "Semua") return saved;
    return saved.filter((s) => (s.folder_name || "Favorit") === activeFolder);
  }, [saved, activeFolder, isLookerPlus]);

  return (
    <AppShell>
      <div className="mx-auto max-w-6xl px-4 py-6 md:px-6 space-y-6">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
          <div>
            <h1 className="text-2xl font-extrabold tracking-tight">
              Destinasi Tersimpan
            </h1>
            <p className="text-sm text-[var(--text-secondary)]">
              Kelola destinasi favorit Anda dan buka pengelompokan Folder di Level Looker.
            </p>
          </div>
          <Link
            href="/"
            className="inline-flex items-center justify-center rounded-xl bg-[#F75726] px-4 py-2 text-xs font-bold text-white"
          >
            + Jelajah Destinasi Baru
          </Link>
        </div>

        {/* Progres NewBee -> Looker */}
        <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5">
          <div className="flex items-center justify-between text-xs font-bold">
            <span className="flex items-center gap-1.5">
              {isLookerPlus ? (
                <>
                  <IconSparkles size={16} className="text-[#F75726]" />
                  Fitur Folder Looker Aktif!
                </>
              ) : (
                <>
                  <IconLock size={16} className="text-[var(--text-secondary)]" />
                  Progres Menuju Level 2 (Looker)
                </>
              )}
            </span>
            <span className="rounded-lg bg-[#FFFC2E] px-2 py-0.5 font-extrabold text-[#000452]">
              {savedCount} / 45 Tersimpan
            </span>
          </div>
          <div className="mt-3 h-2.5 w-full overflow-hidden rounded-full bg-[var(--bg-elevated)]">
            <div
              className="h-full rounded-full bg-[#F75726] transition-all"
              style={{ width: `${progressPct}%` }}
            />
          </div>
        </div>

        {/* Folder Tabs (Looker+) */}
        <div className="flex items-center gap-2 overflow-x-auto pb-1">
          {folders.map((folder) => (
            <button
              key={folder}
              type="button"
              disabled={!isLookerPlus && folder !== "Semua"}
              onClick={() => setActiveFolder(folder)}
              className={`flex shrink-0 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold border cursor-pointer disabled:opacity-50 ${
                activeFolder === folder
                  ? "bg-[#F75726] text-white border-[#F75726]"
                  : "bg-[var(--bg-surface)] border-[var(--border-subtle)]"
              }`}
            >
              <IconFolder size={14} />
              {folder}
            </button>
          ))}
        </div>

        {/* 1 col Mobile / 2 col Tablet / 3 col Desktop */}
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {filtered.map((item) => (
            <DestinationCard key={item.id} destination={item.destination} />
          ))}
        </div>
      </div>
    </AppShell>
  );
}
