"use client";

import React from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { Tooltip } from "@base-ui/react/tooltip";
import {
  IconBookmark,
  IconBuildingStore,
  IconCompass,
  IconMap2,
  IconMoon,
  IconShieldCheck,
  IconSun,
  IconUser,
} from "@tabler/icons-react";
import { useApp } from "@/components/providers/AppProviders";
import { DummyAccountDropdown } from "@/components/auth/DummyAccountDropdown";

interface NavItem {
  href: string;
  label: string;
  Icon: React.ComponentType<{ size?: number; stroke?: number; className?: string }>;
}

const BASE_NAV: NavItem[] = [
  { href: "/", label: "Jelajah", Icon: IconMap2 },
  { href: "/saved", label: "Simpan", Icon: IconBookmark },
  { href: "/trips", label: "Perjalanan", Icon: IconCompass },
  { href: "/profile", label: "Profil", Icon: IconUser },
];

export function AppShell({
  children,
  fullBleed = false,
}: {
  children: React.ReactNode;
  fullBleed?: boolean;
}) {
  const pathname = usePathname();
  const { theme, toggleTheme, user, activeTrip } = useApp();

  const navItems: NavItem[] = [...BASE_NAV];
  if (user?.role === "owner" || user?.role === "admin") {
    navItems.push({
      href: "/owner/dashboard",
      label: "Owner",
      Icon: IconBuildingStore,
    });
  }
  if (user?.role === "admin") {
    navItems.push({ href: "/admin", label: "Admin", Icon: IconShieldCheck });
  }

  return (
    <Tooltip.Provider>
      <div
        className={`${
          fullBleed ? "h-screen overflow-hidden" : "min-h-screen"
        } flex flex-col lg:flex-col md:flex-row bg-[var(--bg-canvas)] text-[var(--text-primary)]`}
      >
        {/* DESKTOP TOP BAR (>= 1024px) */}
        <header className="hidden lg:flex h-16 shrink-0 items-center justify-between border-b border-[var(--border-subtle)] bg-[var(--bg-surface)] px-6 z-30">
          <div className="flex items-center gap-8">
            <Link href="/" className="flex items-center gap-2.5 group">
              <div className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#F75726] text-white shadow-sm">
                <IconMap2 size={20} stroke={2.2} />
              </div>
              <div>
                <span className="text-lg font-extrabold tracking-tight">
                  Jalan<span className="text-[#F75726]">Yuuu</span>
                </span>
                <span className="block text-[10px] font-medium text-[var(--text-secondary)] -mt-1">
                  Explore Anywhere, Easily
                </span>
              </div>
            </Link>

            <nav className="flex items-center gap-1">
              {navItems.map((item) => {
                const active =
                  item.href === "/"
                    ? pathname === "/"
                    : pathname.startsWith(item.href);
                return (
                  <Link
                    key={item.href}
                    href={item.href}
                    className={`flex items-center gap-2 rounded-xl px-3.5 py-2 text-sm font-semibold transition-colors ${
                      active
                        ? "bg-[#F75726] text-white"
                        : "text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[var(--text-primary)]"
                    }`}
                  >
                    <item.Icon size={18} stroke={2} />
                    <span>{item.label}</span>
                  </Link>
                );
              })}
            </nav>
          </div>

          <div className="flex items-center gap-3">
            <DummyAccountDropdown />
            {activeTrip && (
              <Link
                href="/trips"
                className="flex items-center gap-2 rounded-full bg-[#F75726]/15 border border-[#F75726]/40 px-3 py-1.5 text-xs font-bold text-[#F75726]"
              >
                <span className="h-2 w-2 rounded-full bg-[#F75726] animate-pulse" />
                Trip Aktif: {activeTrip.destination_name}
              </Link>
            )}

            <button
              type="button"
              onClick={toggleTheme}
              aria-label="Ubah tema warna"
              className="flex h-9 w-9 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] text-[var(--text-primary)] hover:border-[#F75726] transition-colors cursor-pointer"
            >
              {theme === "dark" ? (
                <IconSun size={18} className="text-[#FFFC2E]" />
              ) : (
                <IconMoon size={18} />
              )}
            </button>

            {user ? (
              <Link
                href="/profile"
                className="flex items-center gap-2.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-3 py-1.5 hover:border-[#F75726] transition-colors"
              >
                <span className="rounded-lg bg-[#FFFC2E] px-2 py-0.5 text-[11px] font-extrabold text-[#000452]">
                  Lv.{user.level} {user.level_name}
                </span>
                <span className="text-sm font-semibold">{user.name}</span>
              </Link>
            ) : (
              <Link
                href="/auth/login"
                className="rounded-xl bg-[#F75726] px-4 py-2 text-sm font-bold text-white hover:opacity-95 transition-opacity"
              >
                Masuk
              </Link>
            )}
          </div>
        </header>

        {/* TABLET LEFT ICON RAIL (768px - 1023px) */}
        <aside className="hidden md:flex lg:hidden w-[72px] shrink-0 flex-col items-center justify-between border-r border-[var(--border-subtle)] bg-[var(--bg-surface)] py-4 z-30">
          <div className="flex flex-col items-center gap-4">
            <Link
              href="/"
              className="flex h-11 w-11 items-center justify-center rounded-2xl bg-[#F75726] text-white shadow-sm"
            >
              <IconMap2 size={22} stroke={2.2} />
            </Link>

            <nav className="flex flex-col items-center gap-2 mt-2">
              {navItems.map((item) => {
                const active =
                  item.href === "/"
                    ? pathname === "/"
                    : pathname.startsWith(item.href);
                return (
                  <Tooltip.Root key={item.href}>
                    <Tooltip.Trigger
                      render={
                        <Link
                          href={item.href}
                          aria-label={item.label}
                          className={`flex h-11 w-11 items-center justify-center rounded-xl transition-colors ${
                            active
                              ? "bg-[#F75726] text-white"
                              : "text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] hover:text-[var(--text-primary)]"
                          }`}
                        >
                          <item.Icon size={21} stroke={2} />
                        </Link>
                      }
                    />
                    <Tooltip.Portal>
                      <Tooltip.Positioner side="right" sideOffset={8}>
                        <Tooltip.Popup className="z-50 rounded-lg bg-[#000452] px-2.5 py-1 text-xs font-semibold text-[#EBECFF] shadow-lg border border-white/15">
                          {item.label}
                        </Tooltip.Popup>
                      </Tooltip.Positioner>
                    </Tooltip.Portal>
                  </Tooltip.Root>
                );
              })}
            </nav>
          </div>

          <div className="flex flex-col items-center gap-3">
            <DummyAccountDropdown compact />
            {user && (
              <Link
                href="/profile"
                className="rounded-lg bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] font-extrabold text-[#000452]"
              >
                Lv.{user.level}
              </Link>
            )}
            <button
              type="button"
              onClick={toggleTheme}
              aria-label="Ubah tema"
              className="flex h-10 w-10 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] cursor-pointer"
            >
              {theme === "dark" ? (
                <IconSun size={18} className="text-[#FFFC2E]" />
              ) : (
                <IconMoon size={18} />
              )}
            </button>
          </div>
        </aside>

        {/* MAIN CONTENT AREA */}
        <main
          className={`flex-1 min-w-0 ${
            fullBleed
              ? "min-h-0 h-[calc(100vh-64px)] md:h-screen lg:h-[calc(100vh-64px)] overflow-hidden"
              : "pb-20 md:pb-6"
          }`}
        >
          {children}
        </main>

        {/* MOBILE BOTTOM NAVIGATION (< 768px) */}
        <nav className="md:hidden fixed bottom-0 inset-x-0 z-40 flex h-16 items-center justify-around border-t border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 backdrop-blur-md px-2">
          {BASE_NAV.map((item) => {
            const active =
              item.href === "/"
                ? pathname === "/"
                : pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex flex-col items-center justify-center gap-0.5 rounded-xl px-3 py-1.5 text-[11px] font-semibold transition-colors ${
                  active
                    ? "text-[#F75726]"
                    : "text-[var(--text-secondary)]"
                }`}
              >
                <item.Icon size={21} stroke={active ? 2.4 : 1.8} />
                <span>{item.label}</span>
              </Link>
            );
          })}
        </nav>
      </div>
    </Tooltip.Provider>
  );
}
