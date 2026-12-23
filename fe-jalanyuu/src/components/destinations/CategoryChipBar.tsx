"use client";

import { CATEGORY_VISUALS, DEFAULT_CATEGORIES } from "@/lib/categories";
import type { Category } from "@/lib/types";
import { IconApps } from "@tabler/icons-react";

export function CategoryChipBar({
  selectedSlug,
  onSelect,
  categories = DEFAULT_CATEGORIES,
}: {
  selectedSlug: string;
  onSelect: (slug: string) => void;
  categories?: Category[];
}) {
  return (
    <div className="flex items-center gap-2 overflow-x-auto pb-1 no-scrollbar">
      <button
        type="button"
        onClick={() => onSelect("all")}
        className={`flex shrink-0 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold border transition-all cursor-pointer ${
          selectedSlug === "all"
            ? "bg-[#F75726] text-white border-[#F75726] shadow-sm"
            : "bg-[var(--bg-surface)] text-[var(--text-primary)] border-[var(--border-subtle)] hover:border-[#F75726]/60"
        }`}
      >
        <IconApps size={15} stroke={2} />
        <span>Semua</span>
      </button>

      {categories.map((cat) => {
        const visual = CATEGORY_VISUALS[cat.slug];
        const Icon = visual?.Icon;
        const active = selectedSlug === cat.slug;
        const color = cat.color || visual?.color || "#6366F1";

        return (
          <button
            key={cat.slug}
            type="button"
            onClick={() => onSelect(cat.slug)}
            style={
              active
                ? { backgroundColor: color, borderColor: color, color: "#FFFFFF" }
                : undefined
            }
            className={`flex shrink-0 items-center gap-1.5 rounded-full px-3.5 py-1.5 text-xs font-bold border transition-all cursor-pointer ${
              active
                ? "shadow-sm"
                : "bg-[var(--bg-surface)] text-[var(--text-primary)] border-[var(--border-subtle)] hover:border-[#F75726]/60"
            }`}
          >
            {Icon && (
              <Icon
                size={15}
                stroke={2}
                className={active ? "text-white" : ""}
              />
            )}
            <span>{cat.name}</span>
          </button>
        );
      })}
    </div>
  );
}
