"use client";

import React, { useState } from "react";
import Link from "next/link";
import {
  IconCheck,
  IconCompass,
  IconFlagCheck,
  IconMapPin,
  IconRoute,
} from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { useApp } from "@/components/providers/AppProviders";
import { getCategoryVisual } from "@/lib/categories";

export default function TripsPage() {
  const { user, trips, activeTrip, completeActiveTrip } = useApp();
  const [distanceInput, setDistanceInput] = useState("18.5");

  const trips15 = user?.trips_15km_count ?? 0;
  const trips40 = user?.trips_40km_count ?? 0;

  return (
    <AppShell>
      <div className="mx-auto max-w-5xl px-4 py-6 md:px-6 space-y-6">
        <div>
          <h1 className="text-2xl font-extrabold tracking-tight">
            Catat & Riwayat Perjalanan
          </h1>
          <p className="text-sm text-[var(--text-secondary)]">
            Catat jarak tempuh perjalanan Anda untuk membuka level Guider dan Traveler.
          </p>
        </div>

        {/* Active Trip Banner */}
        {activeTrip ? (
          <div className="rounded-3xl border-2 border-[#F75726] bg-[var(--bg-surface)] p-5 shadow-lg">
            <div className="flex flex-col md:flex-row md:items-center justify-between gap-4">
              <div>
                <span className="inline-flex items-center gap-1.5 rounded-full bg-[#F75726] px-2.5 py-0.5 text-[11px] font-bold text-white">
                  <span className="h-2 w-2 rounded-full bg-[#FFFC2E] animate-ping" />
                  Perjalanan Sedang Berlangsung
                </span>
                <h2 className="mt-2 text-lg font-extrabold">
                  Menuju {activeTrip.destination_name}
                </h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Masukkan jarak tempuh aktual saat tiba di lokasi:
                </p>
              </div>

              <div className="flex items-center gap-2">
                <input
                  type="number"
                  step="0.5"
                  min="1"
                  value={distanceInput}
                  onChange={(e) => setDistanceInput(e.target.value)}
                  className="h-10 w-24 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-sm font-bold"
                />
                <span className="text-xs font-bold">km</span>
                <button
                  type="button"
                  onClick={() => completeActiveTrip(Number(distanceInput) || 15)}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-[#F75726] px-4 py-2.5 text-xs font-bold text-white cursor-pointer"
                >
                  <IconFlagCheck size={16} />
                  Tiba & Selesaikan
                </button>
              </div>
            </div>
          </div>
        ) : (
          <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#F75726]/15 text-[#F75726]">
                <IconCompass size={22} />
              </div>
              <div>
                <h2 className="text-sm font-extrabold">
                  Belum ada perjalanan aktif
                </h2>
                <p className="text-xs text-[var(--text-secondary)]">
                  Pilih destinasi di peta lalu tekan &ldquo;Mulai Perjalanan&rdquo;.
                </p>
              </div>
            </div>
            <Link
              href="/"
              className="rounded-xl bg-[#F75726] px-4 py-2 text-xs font-bold text-white"
            >
              Pilih Destinasi
            </Link>
          </div>
        )}

        {/* Progres Guider & Traveler */}
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5">
            <div className="flex items-center justify-between">
              <span className="text-sm font-extrabold">Target Level 4: Guider</span>
              <span className="rounded-lg bg-[#FFFC2E] px-2 py-0.5 text-xs font-extrabold text-[#000452]">
                {trips15} / 21 Trip (&ge; 15 km)
              </span>
            </div>
            <div className="mt-3 h-2.5 rounded-full bg-[var(--bg-elevated)] overflow-hidden">
              <div
                className="h-full bg-[#F75726]"
                style={{ width: `${Math.min(100, (trips15 / 21) * 100)}%` }}
              />
            </div>
          </div>

          <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5">
            <div className="flex items-center justify-between">
              <span className="text-sm font-extrabold">Target Level 5: Traveler</span>
              <span className="rounded-lg bg-[#FFFC2E] px-2 py-0.5 text-xs font-extrabold text-[#000452]">
                {trips40} / 15 Trip (&ge; 40 km)
              </span>
            </div>
            <div className="mt-3 h-2.5 rounded-full bg-[var(--bg-elevated)] overflow-hidden">
              <div
                className="h-full bg-[#F75726]"
                style={{ width: `${Math.min(100, (trips40 / 15) * 100)}%` }}
              />
            </div>
          </div>
        </div>

        {/* Riwayat Perjalanan */}
        <div className="space-y-3">
          <h2 className="text-base font-extrabold">Riwayat Perjalanan</h2>
          <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
            {trips
              .filter((t) => t.status === "completed")
              .map((trip) => {
                const visual = getCategoryVisual(trip.category_slug);
                return (
                  <div
                    key={trip.id}
                    className="flex items-center justify-between rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4"
                  >
                    <div className="flex items-center gap-3">
                      <div
                        className="flex h-10 w-10 items-center justify-center rounded-xl text-white"
                        style={{ backgroundColor: visual.color }}
                      >
                        <IconRoute size={20} />
                      </div>
                      <div>
                        <Link
                          href={`/destinations/${trip.destination_id}`}
                          className="text-sm font-bold hover:text-[#F75726]"
                        >
                          {trip.destination_name}
                        </Link>
                        <p className="flex items-center gap-2 text-xs text-[var(--text-secondary)]">
                          <span className="inline-flex items-center gap-0.5">
                            <IconMapPin size={12} /> {trip.distance_km.toFixed(1)} km
                          </span>
                          <span>•</span>
                          <span className="inline-flex items-center gap-0.5 text-emerald-600 dark:text-emerald-400 font-semibold">
                            <IconCheck size={12} /> Selesai
                          </span>
                        </p>
                      </div>
                    </div>
                    <Link
                      href={`/destinations/${trip.destination_id}`}
                      className="rounded-lg border border-[var(--border-subtle)] px-3 py-1.5 text-xs font-bold hover:border-[#F75726]"
                    >
                      Ulas
                    </Link>
                  </div>
                );
              })}
          </div>
        </div>
      </div>
    </AppShell>
  );
}
