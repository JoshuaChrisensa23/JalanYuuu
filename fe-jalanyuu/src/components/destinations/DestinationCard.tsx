"use client";

import Link from "next/link";
import {
  IconBookmark,
  IconBookmarkFilled,
  IconClock,
  IconCrown,
  IconMapPin,
  IconStarFilled,
} from "@tabler/icons-react";
import { getCategoryVisual } from "@/lib/categories";
import { useApp } from "@/components/providers/AppProviders";
import type { Destination } from "@/lib/types";

export function DestinationCard({
  destination,
  compact = false,
  selected = false,
  onSelect,
}: {
  destination: Destination;
  compact?: boolean;
  selected?: boolean;
  onSelect?: (dest: Destination) => void;
}) {
  const { isSaved, toggleSaveDestination } = useApp();
  const saved = isSaved(destination.id);
  const visual = getCategoryVisual(destination.category.slug);
  const CatIcon = visual.Icon;

  return (
    <div
      onClick={() => onSelect?.(destination)}
      className={`group relative rounded-2xl border transition-all ${
        selected
          ? "border-[#F75726] ring-2 ring-[#F75726]/25 bg-[var(--bg-surface)]"
          : "border-[var(--border-subtle)] bg-[var(--bg-surface)] hover:border-[#F75726]/50"
      } ${compact ? "w-64 shrink-0 p-3" : "p-3.5"} cursor-pointer`}
    >
      <div className="flex gap-3">
        {/* Thumbnail */}
        <div
          className={`relative shrink-0 overflow-hidden rounded-xl bg-[var(--bg-elevated)] ${
            compact ? "h-20 w-20" : "h-24 w-24"
          }`}
        >
          {destination.cover_url ? (
            <img
              src={destination.cover_url}
              alt={destination.name}
              className="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
            />
          ) : (
            <div className="flex h-full w-full items-center justify-center">
              <CatIcon size={28} className="text-[var(--text-secondary)]" />
            </div>
          )}

          {destination.is_top5 && (
            <span className="absolute top-1.5 left-1.5 flex items-center gap-0.5 rounded-md bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] font-extrabold text-[#000452] shadow">
              <IconCrown size={11} stroke={2.5} />
              TOP 5
            </span>
          )}
        </div>

        {/* Content */}
        <div className="flex-1 min-w-0 flex flex-col justify-between">
          <div>
            <div className="flex items-start justify-between gap-2">
              <span
                className="inline-flex items-center gap-1 rounded-full px-2 py-0.5 text-[10px] font-bold text-white"
                style={{ backgroundColor: visual.color }}
              >
                <CatIcon size={11} stroke={2.2} />
                {destination.category.name}
              </span>

              <button
                type="button"
                aria-label={saved ? "Hapus simpanan" : "Simpan destinasi"}
                onClick={(e) => {
                  e.stopPropagation();
                  toggleSaveDestination(destination);
                }}
                className="rounded-lg p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[#F75726] cursor-pointer"
              >
                {saved ? (
                  <IconBookmarkFilled size={17} className="text-[#F75726]" />
                ) : (
                  <IconBookmark size={17} />
                )}
              </button>
            </div>

            <Link
              href={`/destinations/${destination.id}`}
              onClick={(e) => e.stopPropagation()}
              className="mt-1 block truncate text-sm font-bold text-[var(--text-primary)] hover:text-[#F75726]"
            >
              {destination.name}
            </Link>

            <p className="truncate text-xs text-[var(--text-secondary)]">
              {destination.city} • {destination.ticket_price}
            </p>
          </div>

          <div className="mt-2 flex items-center justify-between gap-2 text-xs">
            <div className="flex items-center gap-2">
              <span className="inline-flex items-center gap-1 rounded-md bg-[#FFFC2E] px-1.5 py-0.5 font-extrabold text-[#000452]">
                <IconStarFilled size={11} />
                {destination.avg_rating.toFixed(1)}
              </span>
              {destination.distance_km !== undefined && (
                <span className="inline-flex items-center gap-0.5 font-medium text-[var(--text-secondary)]">
                  <IconMapPin size={12} />
                  {destination.distance_km.toFixed(1)} km
                </span>
              )}
            </div>

            <span
              className={`inline-flex items-center gap-1 font-bold ${
                destination.is_open ? "text-emerald-600 dark:text-emerald-400" : "text-slate-500"
              }`}
            >
              <IconClock size={12} />
              {destination.is_open ? "Buka" : "Tutup"}
            </span>
          </div>

          {!compact &&
            (destination.match_reasons?.length || destination.match_score) && (
              <div className="mt-2 flex flex-wrap items-center gap-1.5">
                {destination.match_score !== undefined && (
                  <span className="rounded-md bg-[#F75726]/12 px-1.5 py-0.5 text-[10px] font-extrabold text-[#F75726]">
                    Skor {Math.round(destination.match_score)}
                  </span>
                )}
                {destination.match_reasons?.slice(0, 2).map((reason) => (
                  <span
                    key={reason}
                    className="rounded-md bg-[var(--bg-elevated)] px-1.5 py-0.5 text-[10px] font-semibold text-[var(--text-secondary)]"
                  >
                    {reason}
                  </span>
                ))}
              </div>
            )}
        </div>
      </div>
    </div>
  );
}
