"use client";

import React, { useState } from "react";
import { Tabs } from "@base-ui/react/tabs";
import { IconCheck, IconFlag, IconMapPin, IconShieldCheck, IconX } from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { useApp } from "@/components/providers/AppProviders";
import { DEFAULT_CATEGORIES, getCategoryVisual } from "@/lib/categories";
import { MOCK_OWNER_CLAIMS, MOCK_REPORTS } from "@/lib/mock-data";

export default function AdminConsolePage() {
  const { showToast } = useApp();
  const [claims, setClaims] = useState(MOCK_OWNER_CLAIMS);
  const [reports, setReports] = useState(MOCK_REPORTS);

  const handleClaimAction = (id: number, status: "approved" | "rejected") => {
    setClaims((prev) =>
      prev.map((c) => (c.id === id ? { ...c, status } : c))
    );
    showToast(
      status === "approved"
        ? "Klaim Owner disetujui."
        : "Klaim Owner ditolak."
    );
  };

  const handleReportAction = (id: number, status: "resolved" | "dismissed") => {
    setReports((prev) =>
      prev.map((r) => (r.id === id ? { ...r, status } : r))
    );
    showToast("Status laporan diperbarui.");
  };

  return (
    <AppShell>
      <div className="mx-auto max-w-6xl px-4 py-6 md:px-6 space-y-6">
        <div>
          <span className="inline-flex items-center gap-1 rounded-full bg-[#FFFC2E] px-2.5 py-0.5 text-[11px] font-extrabold text-[#000452]">
            <IconShieldCheck size={14} /> Admin Console
          </span>
          <h1 className="mt-1 text-2xl font-extrabold tracking-tight">
            Verifikasi Owner, Moderasi & Kategori Peta
          </h1>
        </div>

        <Tabs.Root defaultValue="claims" className="space-y-4">
          <Tabs.List className="flex flex-wrap gap-2 border-b border-[var(--border-subtle)] pb-3">
            {[
              { value: "claims", label: "Verifikasi Bukti Owner" },
              { value: "reports", label: "Moderasi Laporan" },
              { value: "categories", label: "Kategori & Ikon Lokasi" },
            ].map((tab) => (
              <Tabs.Tab
                key={tab.value}
                value={tab.value}
                className="rounded-xl px-4 py-2 text-xs font-bold border border-[var(--border-subtle)] bg-[var(--bg-surface)] data-[selected]:bg-[#F75726] data-[selected]:text-white data-[selected]:border-[#F75726] cursor-pointer"
              >
                {tab.label}
              </Tabs.Tab>
            ))}
          </Tabs.List>

          {/* TAB 1: VERIFIKASI OWNER */}
          <Tabs.Panel value="claims" className="space-y-3">
            {claims.map((claim) => (
              <div
                key={claim.id}
                className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 flex flex-col md:flex-row md:items-center justify-between gap-4"
              >
                <div>
                  <span className="rounded-md bg-[var(--bg-elevated)] px-2 py-0.5 text-[10px] font-bold uppercase">
                    Status: {claim.status}
                  </span>
                  <h3 className="mt-1 text-base font-extrabold">
                    {claim.destination_name}
                  </h3>
                  <p className="text-xs text-[var(--text-secondary)]">
                    Pemohon: {claim.user_name} • Dokumen Rahasia:{" "}
                    <strong>{claim.document_url}</strong>
                  </p>
                  <p className="mt-1 text-xs">{claim.notes}</p>
                </div>

                {claim.status === "pending" && (
                  <div className="flex gap-2">
                    <button
                      type="button"
                      onClick={() => handleClaimAction(claim.id, "approved")}
                      className="inline-flex items-center gap-1 rounded-xl bg-emerald-600 px-3.5 py-2 text-xs font-bold text-white cursor-pointer"
                    >
                      <IconCheck size={15} /> Setujui
                    </button>
                    <button
                      type="button"
                      onClick={() => handleClaimAction(claim.id, "rejected")}
                      className="inline-flex items-center gap-1 rounded-xl bg-[#F75726] px-3.5 py-2 text-xs font-bold text-white cursor-pointer"
                    >
                      <IconX size={15} /> Tolak
                    </button>
                  </div>
                )}
              </div>
            ))}
          </Tabs.Panel>

          {/* TAB 2: MODERASI LAPORAN */}
          <Tabs.Panel value="reports" className="space-y-3">
            {reports.map((rep) => (
              <div
                key={rep.id}
                className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 flex flex-col md:flex-row md:items-center justify-between gap-4"
              >
                <div>
                  <span className="inline-flex items-center gap-1 text-xs font-bold text-[#F75726]">
                    <IconFlag size={14} /> Laporan {rep.target_type} ({rep.status})
                  </span>
                  <p className="mt-1 text-sm font-semibold">{rep.reason}</p>
                  <p className="text-xs text-[var(--text-secondary)]">
                    Pelapor: {rep.reporter_name}
                  </p>
                </div>

                {rep.status === "pending" && (
                  <div className="flex gap-2">
                    <button
                      type="button"
                      onClick={() => handleReportAction(rep.id, "resolved")}
                      className="rounded-xl bg-[#F75726] px-3.5 py-2 text-xs font-bold text-white cursor-pointer"
                    >
                      Sembunyikan Konten
                    </button>
                    <button
                      type="button"
                      onClick={() => handleReportAction(rep.id, "dismissed")}
                      className="rounded-xl border border-[var(--border-subtle)] px-3.5 py-2 text-xs font-bold cursor-pointer"
                    >
                      Abaikan
                    </button>
                  </div>
                )}
              </div>
            ))}
          </Tabs.Panel>

          {/* TAB 3: KATEGORI & IKON LOKASI */}
          <Tabs.Panel value="categories">
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4">
              {DEFAULT_CATEGORIES.map((cat) => {
                const visual = getCategoryVisual(cat.slug);
                const CatIcon = visual.Icon;
                return (
                  <div
                    key={cat.slug}
                    className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 flex items-center gap-3.5"
                  >
                    <div
                      className="flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl text-white shadow"
                      style={{ backgroundColor: visual.color }}
                    >
                      <CatIcon size={24} />
                    </div>
                    <div className="min-w-0">
                      <div className="flex items-center gap-2">
                        <h3 className="text-sm font-extrabold">{cat.name}</h3>
                        <span className="text-[10px] font-mono text-[var(--text-secondary)]">
                          {visual.color}
                        </span>
                      </div>
                      <p className="text-xs text-[var(--text-secondary)] truncate">
                        <IconMapPin size={11} className="inline mr-0.5" />
                        {cat.icon_key} — {cat.description}
                      </p>
                    </div>
                  </div>
                );
              })}
            </div>
          </Tabs.Panel>
        </Tabs.Root>
      </div>
    </AppShell>
  );
}
