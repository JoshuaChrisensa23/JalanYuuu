"use client";

import React, { Suspense, useState } from "react";
import { useSearchParams } from "next/navigation";
import { IconLock, IconShieldCheck, IconUpload } from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { useApp } from "@/components/providers/AppProviders";

function OwnerClaimForm() {
  const searchParams = useSearchParams();
  const initialName = searchParams.get("name") || "";
  const { showToast } = useApp();

  const [claimType, setClaimType] = useState<"claim" | "new">("claim");
  const [destName, setDestName] = useState(initialName);
  const [docName, setDocName] = useState("");
  const [notes, setNotes] = useState("");
  const [submitted, setSubmitted] = useState(false);

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitted(true);
    showToast("Pengajuan Owner dikirim untuk pemeriksaan rahasia oleh Admin.");
  };

  return (
    <div className="mx-auto max-w-2xl px-4 py-6 md:px-6 space-y-6">
      <div>
        <h1 className="text-2xl font-extrabold tracking-tight">
          Pengajuan Peran Owner
        </h1>
        <p className="text-sm text-[var(--text-secondary)]">
          Klaim destinasi yang sudah terdaftar atau ajukan destinasi baru dengan bukti kepemilikan sah.
        </p>
      </div>

      <div className="flex items-start gap-3 rounded-2xl border border-[#F75726]/30 bg-[#F75726]/10 p-4 text-xs">
        <IconLock size={18} className="text-[#F75726] shrink-0 mt-0.5" />
        <div>
          <strong className="text-[#F75726]">Privasi & Keamanan Dokumen:</strong>{" "}
          Dokumen bukti kepemilikan (izin usaha, surat kuasa, atau foto titik lokasi aktif) disimpan secara rahasia dan hanya dapat diperiksa oleh Admin.
        </div>
      </div>

      {submitted ? (
        <div className="rounded-3xl border border-emerald-500/40 bg-[var(--bg-surface)] p-6 text-center space-y-2">
          <IconShieldCheck size={36} className="mx-auto text-emerald-500" />
          <h2 className="text-lg font-extrabold">
            Status: Menunggu Pemeriksaan Admin
          </h2>
          <p className="text-xs text-[var(--text-secondary)]">
            Pengajuan untuk <strong>{destName}</strong> sedang ditinjau. Anda akan mendapatkan hak akses Owner setelah disetujui.
          </p>
        </div>
      ) : (
        <form
          onSubmit={handleSubmit}
          className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6 space-y-4"
        >
          <div className="grid grid-cols-2 gap-2">
            <button
              type="button"
              onClick={() => setClaimType("claim")}
              className={`rounded-xl py-2.5 text-xs font-bold border cursor-pointer ${
                claimType === "claim"
                  ? "bg-[#F75726] text-white border-[#F75726]"
                  : "bg-[var(--bg-elevated)] border-[var(--border-subtle)]"
              }`}
            >
              Klaim Destinasi Existing
            </button>
            <button
              type="button"
              onClick={() => setClaimType("new")}
              className={`rounded-xl py-2.5 text-xs font-bold border cursor-pointer ${
                claimType === "new"
                  ? "bg-[#F75726] text-white border-[#F75726]"
                  : "bg-[var(--bg-elevated)] border-[var(--border-subtle)]"
              }`}
            >
              Daftarkan Destinasi Baru
            </button>
          </div>

          <div>
            <label className="block text-xs font-bold mb-1">
              Nama Destinasi / Usaha
            </label>
            <input
              type="text"
              required
              value={destName}
              onChange={(e) => setDestName(e.target.value)}
              placeholder="Contoh: Kawah Putih Ciwidey"
              className="h-11 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3.5 text-sm"
            />
          </div>

          <div>
            <label className="block text-xs font-bold mb-1">
              Dokumen Bukti Kepemilikan (PDF / JPG / PNG)
            </label>
            <label className="flex items-center justify-center gap-2 rounded-2xl border-2 border-dashed border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-6 text-xs font-bold cursor-pointer hover:border-[#F75726]">
              <IconUpload size={18} className="text-[#F75726]" />
              <span>{docName || "Pilih file bukti kepemilikan..."}</span>
              <input
                type="file"
                required
                className="hidden"
                onChange={(e) =>
                  setDocName(e.target.files?.[0]?.name || "dokumen-bukti.pdf")
                }
              />
            </label>
          </div>

          <div>
            <label className="block text-xs font-bold mb-1">
              Catatan Tambahan
            </label>
            <textarea
              rows={3}
              value={notes}
              onChange={(e) => setNotes(e.target.value)}
              placeholder="Jelaskan posisi Anda sebagai pengelola/pemilik..."
              className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-3 text-sm"
            />
          </div>

          <button
            type="submit"
            className="w-full rounded-xl bg-[#F75726] py-3 text-sm font-bold text-white cursor-pointer"
          >
            Kirim Pengajuan Bukti Owner
          </button>
        </form>
      )}
    </div>
  );
}

export default function OwnerClaimPage() {
  return (
    <AppShell>
      <Suspense fallback={<div className="p-6 text-sm">Memuat...</div>}>
        <OwnerClaimForm />
      </Suspense>
    </AppShell>
  );
}
