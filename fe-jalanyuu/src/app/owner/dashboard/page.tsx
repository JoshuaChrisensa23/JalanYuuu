"use client";

import React, { useState } from "react";
import { IconCheck, IconClock, IconMessageReply, IconRosetteDiscountCheck } from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { useApp } from "@/components/providers/AppProviders";
import { MOCK_DESTINATIONS, MOCK_REVIEWS } from "@/lib/mock-data";

export default function OwnerDashboardPage() {
  const { showToast } = useApp();
  const [myDests, setMyDests] = useState(
    MOCK_DESTINATIONS.filter((d) => d.owner_id !== null)
  );
  const [conditionText, setConditionText] = useState(
    myDests[0]?.current_condition || ""
  );
  const [replyText, setReplyText] = useState("");
  const [reviews, setReviews] = useState(MOCK_REVIEWS);

  const handleConfirmCondition = (id: number) => {
    setMyDests((prev) =>
      prev.map((d) =>
        d.id === id
          ? {
              ...d,
              current_condition: conditionText,
              condition_updated_at: new Date().toISOString(),
            }
          : d
      )
    );
    showToast("Kondisi terkini destinasi dikonfirmasi & diperbarui!");
  };

  const handleReply = (revId: number) => {
    if (!replyText.trim()) return;
    setReviews((prev) =>
      prev.map((r) =>
        r.id === revId
          ? { ...r, owner_reply: replyText.trim(), owner_replied_at: new Date().toISOString() }
          : r
      )
    );
    setReplyText("");
    showToast("Balasan resmi Owner dipublikasikan.");
  };

  return (
    <AppShell>
      <div className="mx-auto max-w-6xl px-4 py-6 md:px-6 space-y-6">
        <div className="flex flex-col md:flex-row md:items-center justify-between gap-3">
          <div>
            <span className="inline-flex items-center gap-1 rounded-full bg-[#FFFC2E] px-2.5 py-0.5 text-[11px] font-extrabold text-[#000452]">
              <IconRosetteDiscountCheck size={14} /> Owner Terverifikasi
            </span>
            <h1 className="mt-1 text-2xl font-extrabold tracking-tight">
              Portal Pengelola Destinasi
            </h1>
            <p className="text-sm text-[var(--text-secondary)]">
              Anda hanya dapat mengubah informasi destinasi milik Anda sendiri.
            </p>
          </div>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
          {/* Kelola & Konfirmasi Kondisi */}
          <div className="space-y-4">
            <h2 className="text-base font-extrabold">Destinasi Milik Anda</h2>
            {myDests.map((dest) => (
              <div
                key={dest.id}
                className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 space-y-3"
              >
                <div className="flex items-center justify-between">
                  <h3 className="text-base font-extrabold">{dest.name}</h3>
                  <span className="inline-flex items-center gap-1 text-xs font-bold text-emerald-600 dark:text-emerald-400">
                    <IconClock size={14} /> {dest.operational_hours}
                  </span>
                </div>

                <div>
                  <label className="block text-xs font-bold mb-1">
                    Update Kondisi Lapangan Terkini
                  </label>
                  <input
                    type="text"
                    value={conditionText}
                    onChange={(e) => setConditionText(e.target.value)}
                    className="h-10 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-sm"
                  />
                </div>

                <button
                  type="button"
                  onClick={() => handleConfirmCondition(dest.id)}
                  className="inline-flex items-center gap-1.5 rounded-xl bg-[#F75726] px-4 py-2 text-xs font-bold text-white cursor-pointer"
                >
                  <IconCheck size={15} />
                  Konfirmasi Info Terkini
                </button>
              </div>
            ))}
          </div>

          {/* Balas Ulasan */}
          <div className="space-y-4">
            <h2 className="text-base font-extrabold">Ulasan Masuk</h2>
            {reviews.map((rev) => (
              <div
                key={rev.id}
                className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 space-y-3"
              >
                <div className="flex items-center justify-between">
                  <span className="text-sm font-bold">{rev.user.name}</span>
                  <span className="text-xs font-bold text-[#F75726]">
                    {"★".repeat(rev.rating)}
                  </span>
                </div>
                <p className="text-sm text-[var(--text-secondary)]">
                  {rev.comment}
                </p>

                {rev.owner_reply ? (
                  <div className="rounded-xl border-l-4 border-[#F75726] bg-[var(--bg-elevated)] p-3 text-xs">
                    <strong>Balasan Anda:</strong> {rev.owner_reply}
                  </div>
                ) : (
                  <div className="flex gap-2">
                    <input
                      type="text"
                      value={replyText}
                      onChange={(e) => setReplyText(e.target.value)}
                      placeholder="Tulis balasan resmi..."
                      className="h-9 flex-1 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-xs"
                    />
                    <button
                      type="button"
                      onClick={() => handleReply(rev.id)}
                      className="inline-flex items-center gap-1 rounded-xl bg-[#F75726] px-3 text-xs font-bold text-white cursor-pointer"
                    >
                      <IconMessageReply size={14} /> Balas
                    </button>
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      </div>
    </AppShell>
  );
}
