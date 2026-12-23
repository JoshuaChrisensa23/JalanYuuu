"use client";

import React, { useState } from "react";
import { Popover } from "@base-ui/react/popover";
import { IconCheck, IconChevronDown, IconUsers } from "@tabler/icons-react";
import { useApp } from "@/components/providers/AppProviders";
import { DUMMY_ACCOUNTS } from "@/lib/dummy-accounts";

export function DummyAccountDropdown({ compact = false }: { compact?: boolean }) {
  const { user, loginAsUser, logout } = useApp();
  const [open, setOpen] = useState(false);

  const currentLabel = user
    ? `${user.role === "user" ? `Lv.${user.level}` : user.role.toUpperCase()} • ${user.name}`
    : "Guest (Tamu)";

  const handleSelect = (optionId: string) => {
    const found = DUMMY_ACCOUNTS.find((a) => a.id === optionId);
    if (!found) return;
    if (!found.user) {
      logout();
    } else {
      loginAsUser(found.user);
    }
    setOpen(false);
  };

  return (
    <Popover.Root open={open} onOpenChange={setOpen}>
      <Popover.Trigger
        aria-label="Pilih akun dummy"
        className="flex h-9 items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-2.5 text-xs font-bold text-[var(--text-primary)] hover:border-[#F75726] transition-colors cursor-pointer"
      >
        <IconUsers size={15} className="text-[#F75726] shrink-0" />
        {!compact && (
          <span className="max-w-[140px] truncate">{currentLabel}</span>
        )}
        <IconChevronDown size={14} className="text-[var(--text-secondary)] shrink-0" />
      </Popover.Trigger>

      <Popover.Portal>
        <Popover.Positioner side="bottom" align="end" sideOffset={8}>
          <Popover.Popup className="z-50 w-72 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-2 shadow-2xl">
            <div className="px-2.5 py-1.5 border-b border-[var(--border-subtle)] mb-1">
              <p className="text-xs font-extrabold text-[var(--text-primary)]">
                Switch Akun Dummy (Demo)
              </p>
              <p className="text-[11px] text-[var(--text-secondary)]">
                Uji cepat setiap Role &amp; 5 Level pengguna
              </p>
            </div>

            <div className="max-h-72 overflow-y-auto space-y-0.5">
              {DUMMY_ACCOUNTS.map((acc) => {
                const isSelected = acc.user
                  ? user?.email === acc.user.email
                  : user === null;

                return (
                  <button
                    key={acc.id}
                    type="button"
                    onClick={() => handleSelect(acc.id)}
                    className={`flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-xs transition-colors cursor-pointer ${
                      isSelected
                        ? "bg-[#F75726]/15 text-[var(--text-primary)]"
                        : "hover:bg-[var(--bg-surface)] text-[var(--text-primary)]"
                    }`}
                  >
                    <div className="min-w-0">
                      <p className="font-bold truncate">{acc.label}</p>
                      <p className="text-[10px] text-[var(--text-secondary)] truncate">
                        {acc.email || "Tanpa login (Akses Publik)"}
                      </p>
                    </div>
                    <div className="flex items-center gap-1.5 shrink-0">
                      <span className="rounded-md bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] font-extrabold text-[#000452]">
                        {acc.badge}
                      </span>
                      {isSelected && (
                        <IconCheck size={14} className="text-[#F75726]" />
                      )}
                    </div>
                  </button>
                );
              })}
            </div>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );
}
