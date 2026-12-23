"use client";

import React, { Suspense, use, useEffect, useState } from "react";
import Link from "next/link";
import { Dialog } from "@base-ui/react/dialog";
import {
  IconArrowLeft,
  IconBookmark,
  IconBookmarkFilled,
  IconClock,
  IconFlag,
  IconMapPin,
  IconMessagePlus,
  IconNavigation,
  IconRadar2,
  IconRosetteDiscountCheck,
  IconShieldCheck,
  IconStarFilled,
  IconTicket,
  IconX,
} from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { useApp } from "@/components/providers/AppProviders";
import { fetchDestinationById } from "@/lib/api";
import { getCategoryVisual } from "@/lib/categories";
import {
  checkGeofence,
  DEFAULT_GEOFENCE_RADIUS_M,
  reverseGeocode,
  type GeofenceCheckResult,
} from "@/lib/geo";
import type { Destination, GalleryPhoto, Review } from "@/lib/types";

function DestinationDetailContent({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const destId = Number(id);
  const { user, isSaved, toggleSaveDestination, startTrip, showToast } =
    useApp();

  const [destination, setDestination] = useState<Destination | null>(null);
  const [gallery, setGallery] = useState<GalleryPhoto[]>([]);
  const [reviews, setReviews] = useState<Review[]>([]);
  const [loading, setLoading] = useState(true);

  // Review Dialog State
  const [reviewOpen, setReviewOpen] = useState(false);
  const [rating, setRating] = useState(5);
  const [comment, setComment] = useState("");
  const [photoCaption, setPhotoCaption] = useState("");

  // Save Folder State (Looker+)
  const [folderName, setFolderName] = useState("Favorit");

  // Geocoding & Geofencing State
  const [geocodedAddress, setGeocodedAddress] = useState<string>("");
  const [geofenceResult, setGeofenceResult] =
    useState<GeofenceCheckResult | null>(null);

  useEffect(() => {
    let active = true;
    fetchDestinationById(destId).then((res) => {
      if (!active) return;
      setDestination(res.destination);
      setGallery(res.gallery);
      setReviews(res.reviews);
      setLoading(false);
      if (res.destination) {
        reverseGeocode(
          res.destination.latitude,
          res.destination.longitude
        ).then((geo) => {
          if (active) setGeocodedAddress(geo.display_name);
        });
      }
    });
    return () => {
      active = false;
    };
  }, [destId]);

  const handleCheckGeofence = () => {
    if (!destination) return;
    if (!navigator.geolocation) {
      showToast("Browser tidak mendukung geolokasi untuk cek geofence.");
      return;
    }
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        const result = checkGeofence(
          pos.coords.latitude,
          pos.coords.longitude,
          destination,
          DEFAULT_GEOFENCE_RADIUS_M
        );
        setGeofenceResult(result);
        showToast(
          result.inside
            ? `Anda berada di dalam Geofence (${result.distanceMeters}m)!`
            : `Jarak Anda ${(result.distanceMeters / 1000).toFixed(
                2
              )} km dari geofence ${result.radiusMeters}m.`
        );
      },
      () => {
        showToast("Izin GPS ditolak. Tidak dapat membaca posisi geofence.");
      }
    );
  };

  const handleSubmitReview = (e: React.FormEvent) => {
    e.preventDefault();
    if (!user) {
      showToast("Silakan masuk akun untuk menulis ulasan.");
      return;
    }
    if (!comment.trim()) return;

    const newRev: Review = {
      id: Date.now(),
      user_id: user.id,
      user: {
        id: user.id,
        name: user.name,
        level: user.level,
        level_name: user.level_name,
      },
      destination_id: destId,
      rating,
      comment: comment.trim(),
      created_at: new Date().toISOString(),
    };
    setReviews((prev) => [newRev, ...prev]);

    if (photoCaption.trim()) {
      setGallery((prev) => [
        {
          id: `local-${Date.now()}`,
          destination_id: destId,
          url: "https://images.unsplash.com/photo-1501785888041-af3ef285b470?auto=format&fit=crop&w=900&q=80",
          caption: photoCaption.trim(),
          uploader_name: user.name,
          uploader_level: user.level_name,
          is_official_owner: false,
          priority_score: user.level >= 3 ? 80 : 40,
          created_at: new Date().toISOString(),
        },
        ...prev,
      ]);
    }

    setComment("");
    setPhotoCaption("");
    setReviewOpen(false);
    showToast("Ulasan Anda ditambahkan & progres Reviewer diperbarui!");
  };

  if (loading) {
    return (
      <AppShell>
        <div className="mx-auto max-w-6xl p-6">
          <div className="h-64 animate-pulse rounded-3xl bg-[var(--bg-surface)]" />
        </div>
      </AppShell>
    );
  }

  if (!destination) {
    return (
      <AppShell>
        <div className="mx-auto max-w-3xl p-8 text-center">
          <h1 className="text-xl font-bold">Destinasi tidak ditemukan</h1>
          <Link
            href="/"
            className="mt-4 inline-flex items-center gap-2 rounded-xl bg-[#F75726] px-4 py-2 text-sm font-bold text-white"
          >
            <IconArrowLeft size={16} /> Kembali ke Peta
          </Link>
        </div>
      </AppShell>
    );
  }

  const visual = getCategoryVisual(destination.category?.slug);
  const CatIcon = visual.Icon;
  const saved = isSaved(destination.id);
  const canUseFolders = (user?.level ?? 1) >= 2;

  return (
    <AppShell>
      <div className="mx-auto max-w-6xl px-4 py-5 md:px-6">
        <div className="mb-4 flex items-center justify-between">
          <Link
            href="/"
            className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-1.5 text-xs font-bold hover:border-[#F75726]"
          >
            <IconArrowLeft size={15} />
            Kembali ke Peta
          </Link>

          <button
            type="button"
            onClick={() => showToast("Laporan konten dikirim ke tim Admin.")}
            className="inline-flex items-center gap-1 text-xs font-semibold text-[var(--text-secondary)] hover:text-[#F75726] cursor-pointer"
          >
            <IconFlag size={14} /> Laporkan Info
          </button>
        </div>

        {/* GALLERY WISATA (Priority: Official Owner -> High Level -> Visitor) */}
        <section className="grid grid-cols-1 md:grid-cols-4 gap-3">
          <div className="md:col-span-2 md:row-span-2 relative h-64 md:h-80 overflow-hidden rounded-3xl bg-[var(--bg-surface)]">
            <img
              src={gallery[0]?.url || destination.cover_url}
              alt={destination.name}
              className="h-full w-full object-cover"
            />
            {gallery[0]?.is_official_owner && (
              <span className="absolute bottom-3 left-3 inline-flex items-center gap-1 rounded-full bg-[#000452]/85 px-3 py-1 text-xs font-bold text-[#FFFC2E] backdrop-blur">
                <IconRosetteDiscountCheck size={14} /> Foto Resmi Owner
              </span>
            )}
          </div>
          {gallery.slice(1, 5).map((photo) => (
            <div
              key={photo.id}
              className="relative h-36 md:h-[154px] overflow-hidden rounded-2xl bg-[var(--bg-surface)]"
            >
              <img
                src={photo.url}
                alt={photo.caption}
                className="h-full w-full object-cover"
              />
              <span className="absolute bottom-2 left-2 rounded-md bg-black/65 px-2 py-0.5 text-[10px] font-semibold text-white">
                {photo.uploader_name} ({photo.uploader_level})
              </span>
            </div>
          ))}
        </section>

        {/* 2-COLUMN CONTENT ON DESKTOP/TABLET */}
        <div className="mt-6 grid grid-cols-1 lg:grid-cols-3 gap-6">
          <div className="lg:col-span-2 space-y-6">
            <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 md:p-6">
              <div className="flex flex-wrap items-center gap-2">
                <span
                  className="inline-flex items-center gap-1.5 rounded-full px-3 py-1 text-xs font-bold text-white"
                  style={{ backgroundColor: visual.color }}
                >
                  <CatIcon size={14} />
                  {destination.category?.name || visual.name}
                </span>
                <span className="inline-flex items-center gap-1 rounded-full bg-[#FFFC2E] px-2.5 py-1 text-xs font-extrabold text-[#000452]">
                  <IconStarFilled size={12} />
                  {destination.avg_rating.toFixed(1)} ({destination.review_count}{" "}
                  ulasan)
                </span>
              </div>

              <h1 className="mt-3 text-2xl md:text-3xl font-extrabold tracking-tight">
                {destination.name}
              </h1>
              <p className="mt-1 flex items-center gap-1.5 text-sm text-[var(--text-secondary)]">
                <IconMapPin size={16} className="text-[#F75726] shrink-0" />
                {destination.address}, {destination.city}
              </p>

              <p className="mt-4 text-sm leading-relaxed text-[var(--text-primary)]">
                {destination.description}
              </p>
            </div>

            {/* ULASAN PENGUNJUNG + BALASAN OWNER */}
            <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 md:p-6">
              <div className="flex items-center justify-between mb-4">
                <h2 className="text-lg font-extrabold">Ulasan Pengunjung</h2>

                <Dialog.Root open={reviewOpen} onOpenChange={setReviewOpen}>
                  <Dialog.Trigger className="inline-flex items-center gap-1.5 rounded-xl bg-[#F75726] px-3.5 py-2 text-xs font-bold text-white hover:opacity-95 cursor-pointer">
                    <IconMessagePlus size={16} />
                    Tulis Ulasan & Foto
                  </Dialog.Trigger>
                  <Dialog.Portal>
                    <Dialog.Backdrop className="fixed inset-0 z-50 bg-[#000452]/60 backdrop-blur-sm" />
                    <Dialog.Popup className="fixed left-1/2 top-1/2 z-50 w-[92vw] max-w-md -translate-x-1/2 -translate-y-1/2 rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-6 shadow-2xl">
                      <div className="flex items-center justify-between">
                        <Dialog.Title className="text-lg font-extrabold">
                          Tulis Ulasan Destinasi
                        </Dialog.Title>
                        <Dialog.Close className="rounded-lg p-1 hover:bg-[var(--bg-elevated)] cursor-pointer">
                          <IconX size={18} />
                        </Dialog.Close>
                      </div>

                      <form onSubmit={handleSubmitReview} className="mt-4 space-y-4">
                        <div>
                          <label className="block text-xs font-bold mb-1.5">
                            Penilaian
                          </label>
                          <div className="flex gap-2">
                            {[1, 2, 3, 4, 5].map((num) => (
                              <button
                                key={num}
                                type="button"
                                onClick={() => setRating(num)}
                                className={`flex h-9 w-9 items-center justify-center rounded-xl border font-bold cursor-pointer ${
                                  rating >= num
                                    ? "bg-[#FFFC2E] border-[#000452] text-[#000452]"
                                    : "bg-[var(--bg-elevated)] border-[var(--border-subtle)]"
                                }`}
                              >
                                ★
                              </button>
                            ))}
                          </div>
                        </div>

                        <div>
                          <label className="block text-xs font-bold mb-1">
                            Ceritakan Pengalamanmu
                          </label>
                          <textarea
                            rows={3}
                            required
                            value={comment}
                            onChange={(e) => setComment(e.target.value)}
                            placeholder="Suasana, akses jalan, dan tips berkunjung..."
                            className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-3 text-sm focus:border-[#F75726] focus:outline-none"
                          />
                        </div>

                        <div>
                          <label className="block text-xs font-bold mb-1">
                            Keterangan Foto Wisata (Opsional)
                          </label>
                          <input
                            type="text"
                            value={photoCaption}
                            onChange={(e) => setPhotoCaption(e.target.value)}
                            placeholder="Misal: Pemandangan pagi dari gardu pandang"
                            className="h-10 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-sm focus:border-[#F75726] focus:outline-none"
                          />
                        </div>

                        <button
                          type="submit"
                          className="w-full rounded-xl bg-[#F75726] py-2.5 text-sm font-bold text-white cursor-pointer"
                        >
                          Kirim Ulasan
                        </button>
                      </form>
                    </Dialog.Popup>
                  </Dialog.Portal>
                </Dialog.Root>
              </div>

              <div className="space-y-4">
                {reviews.map((rev) => (
                  <div
                    key={rev.id}
                    className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-4"
                  >
                    <div className="flex items-center justify-between">
                      <div className="flex items-center gap-2">
                        <span className="text-sm font-bold">
                          {rev.user.name}
                        </span>
                        <span className="rounded-md bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] font-extrabold text-[#000452]">
                          {rev.user.level_name}
                        </span>
                      </div>
                      <span className="text-xs font-bold text-[#F75726]">
                        {"★".repeat(rev.rating)}
                      </span>
                    </div>
                    <p className="mt-2 text-sm">{rev.comment}</p>

                    {rev.owner_reply && (
                      <div className="mt-3 rounded-xl border-l-4 border-[#F75726] bg-[var(--bg-surface)] p-3 text-xs">
                        <span className="font-extrabold text-[#F75726]">
                          Balasan Resmi Owner:
                        </span>
                        <p className="mt-1 text-[var(--text-secondary)]">
                          {rev.owner_reply}
                        </p>
                      </div>
                    )}
                  </div>
                ))}
              </div>
            </div>
          </div>

          {/* STICKY RIGHT COLUMN: ESTIMASI LOKASI & KONDISI + CTA */}
          <aside className="space-y-4">
            <div className="rounded-3xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-5 space-y-4 sticky top-6">
              <h2 className="text-base font-extrabold">
                Estimasi Lokasi & Kondisi
              </h2>

              <div className="grid grid-cols-2 gap-2.5 text-xs">
                <div className="rounded-2xl bg-[var(--bg-elevated)] p-3">
                  <span className="text-[var(--text-secondary)]">Jarak</span>
                  <p className="mt-0.5 text-base font-extrabold">
                    {destination.distance_km ?? 3.4} km
                  </p>
                </div>
                <div className="rounded-2xl bg-[var(--bg-elevated)] p-3">
                  <span className="text-[var(--text-secondary)]">
                    Waktu Tempuh
                  </span>
                  <p className="mt-0.5 text-base font-extrabold">
                    ± {destination.travel_minutes ?? 12} mnt
                  </p>
                </div>
              </div>

              <div className="space-y-2.5 text-xs">
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-1.5 text-[var(--text-secondary)]">
                    <IconClock size={15} /> Jam Operasional
                  </span>
                  <span className="font-bold">
                    {destination.operational_hours}
                  </span>
                </div>
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-1.5 text-[var(--text-secondary)]">
                    <IconTicket size={15} /> Harga Tiket
                  </span>
                  <span className="font-bold">{destination.ticket_price}</span>
                </div>
              </div>

              <div className="rounded-2xl border border-[#F75726]/30 bg-[#F75726]/10 p-3.5 text-xs">
                <span className="font-extrabold text-[#F75726]">
                  Kondisi Lapangan Terkini:
                </span>
                <p className="mt-1 font-medium text-[var(--text-primary)]">
                  {destination.current_condition}
                </p>
              </div>

              {/* Geocoding & Geofencing Data */}
              <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-3.5 text-xs space-y-2">
                <div className="flex items-center justify-between">
                  <span className="flex items-center gap-1.5 font-extrabold text-[var(--text-primary)]">
                    <IconRadar2 size={15} className="text-[#F75726]" />
                    Geocoding &amp; Geofencing
                  </span>
                  <span className="rounded-md bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] font-extrabold text-[#000452]">
                    Radius {DEFAULT_GEOFENCE_RADIUS_M}m
                  </span>
                </div>
                <p className="text-[11px] text-[var(--text-secondary)]">
                  Koordinat: {destination.latitude.toFixed(5)},{" "}
                  {destination.longitude.toFixed(5)}
                </p>
                {geocodedAddress && (
                  <p className="text-[11px] text-[var(--text-secondary)] line-clamp-2">
                    Geocoding: {geocodedAddress}
                  </p>
                )}
                {geofenceResult && (
                  <p
                    className={`font-bold ${
                      geofenceResult.inside
                        ? "text-emerald-600 dark:text-emerald-400"
                        : "text-[#F75726]"
                    }`}
                  >
                    {geofenceResult.inside
                      ? `✓ Di dalam area geofence (${geofenceResult.distanceMeters}m)`
                      : `• Jarak ${(geofenceResult.distanceMeters / 1000).toFixed(
                          2
                        )} km dari pusat geofence`}
                  </p>
                )}
                <button
                  type="button"
                  onClick={handleCheckGeofence}
                  className="w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] py-1.5 text-[11px] font-bold hover:border-[#F75726] cursor-pointer"
                >
                  Cek Posisi Geofence (GPS)
                </button>
              </div>

              {canUseFolders && !saved && (
                <div>
                  <label className="block text-[11px] font-bold text-[var(--text-secondary)] mb-1">
                    Simpan ke Folder (Fitur Looker+)
                  </label>
                  <input
                    type="text"
                    value={folderName}
                    onChange={(e) => setFolderName(e.target.value)}
                    className="h-9 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 text-xs font-semibold"
                  />
                </div>
              )}

              <div className="flex flex-col gap-2.5 pt-1">
                <button
                  type="button"
                  onClick={() => startTrip(destination)}
                  className="flex w-full items-center justify-center gap-2 rounded-xl bg-[#F75726] py-3 text-sm font-bold text-white hover:opacity-95 cursor-pointer"
                >
                  <IconNavigation size={18} />
                  Mulai Perjalanan
                </button>

                <button
                  type="button"
                  onClick={() => toggleSaveDestination(destination, folderName)}
                  className="flex w-full items-center justify-center gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] py-2.5 text-sm font-bold hover:border-[#F75726] cursor-pointer"
                >
                  {saved ? (
                    <>
                      <IconBookmarkFilled size={18} className="text-[#F75726]" />
                      Tersimpan
                    </>
                  ) : (
                    <>
                      <IconBookmark size={18} />
                      Simpan Destinasi
                    </>
                  )}
                </button>

                {!destination.owner_id && (
                  <Link
                    href={`/owner/claim?destId=${destination.id}&name=${encodeURIComponent(
                      destination.name
                    )}`}
                    className="flex w-full items-center justify-center gap-1.5 rounded-xl py-2 text-xs font-bold text-[var(--text-secondary)] hover:text-[#F75726]"
                  >
                    <IconShieldCheck size={15} />
                    Anda Pemilik? Klaim Destinasi Ini
                  </Link>
                )}
              </div>
            </div>
          </aside>
        </div>
      </div>
    </AppShell>
  );
}

export default function DestinationDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  return (
    <Suspense
      fallback={
        <div className="min-h-screen bg-[var(--bg-canvas)] p-6">
          <div className="mx-auto max-w-6xl h-64 animate-pulse rounded-3xl bg-[var(--bg-surface)]" />
        </div>
      }
    >
      <DestinationDetailContent params={params} />
    </Suspense>
  );
}
