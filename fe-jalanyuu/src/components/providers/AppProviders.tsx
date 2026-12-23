"use client";

import React, { createContext, useContext, useEffect, useState } from "react";
import { evaluateUserLevel } from "@/lib/levels";
import { MOCK_SAVED, MOCK_TRIPS } from "@/lib/mock-data";
import type {
  CategorySlug,
  Destination,
  SavedDestination,
  Trip,
  User,
} from "@/lib/types";

type ThemeMode = "light" | "dark";

interface AppContextValue {
  theme: ThemeMode;
  toggleTheme: () => void;
  user: User | null;
  loginAsUser: (user: User, token?: string) => void;
  logout: () => void;
  saved: SavedDestination[];
  toggleSaveDestination: (dest: Destination, folderName?: string) => void;
  isSaved: (destId: number) => boolean;
  trips: Trip[];
  activeTrip: Trip | null;
  startTrip: (dest: Destination) => void;
  completeActiveTrip: (distanceKm: number) => void;
  preferences: CategorySlug[];
  updatePreferences: (slugs: CategorySlug[]) => void;
  toastMessage: string | null;
  showToast: (msg: string) => void;
}

const AppContext = createContext<AppContextValue | undefined>(undefined);

const DEFAULT_DEMO_USER: User = {
  id: 2,
  name: "Nadia Pratama",
  email: "nadia@jalanyuuu.id",
  role: "user",
  level: 2,
  level_name: "Looker",
  preferences: "alam,kuliner,spot-foto",
  saved_count: 46,
  review_count: 14,
  trips_15km_count: 6,
  trips_40km_count: 2,
};

export function AppProviders({ children }: { children: React.ReactNode }) {
  const [theme, setTheme] = useState<ThemeMode>("light");
  const [user, setUser] = useState<User | null>(DEFAULT_DEMO_USER);
  const [saved, setSaved] = useState<SavedDestination[]>(MOCK_SAVED);
  const [trips, setTrips] = useState<Trip[]>(MOCK_TRIPS);
  const [preferences, setPreferences] = useState<CategorySlug[]>([
    "alam",
    "kuliner",
    "spot-foto",
  ]);
  const [toastMessage, setToastMessage] = useState<string | null>(null);

  useEffect(() => {
    const stored = localStorage.getItem("jy_theme") as ThemeMode | null;
    const initial =
      stored ||
      (window.matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light");
    document.documentElement.classList.toggle("dark", initial === "dark");
    queueMicrotask(() => setTheme(initial));
  }, []);

  const showToast = (msg: string) => {
    setToastMessage(msg);
    setTimeout(() => {
      setToastMessage((prev) => (prev === msg ? null : prev));
    }, 3500);
  };

  const toggleTheme = () => {
    setTheme((prev) => {
      const next: ThemeMode = prev === "light" ? "dark" : "light";
      localStorage.setItem("jy_theme", next);
      document.documentElement.classList.toggle("dark", next === "dark");
      return next;
    });
  };

  const loginAsUser = (nextUser: User, token?: string) => {
    if (token) localStorage.setItem("jy_token", token);
    setUser(nextUser);
    if (nextUser.preferences) {
      setPreferences(
        nextUser.preferences.split(",").filter(Boolean) as CategorySlug[]
      );
    }
    showToast(`Selamat datang, ${nextUser.name}!`);
  };

  const logout = () => {
    localStorage.removeItem("jy_token");
    setUser(null);
    showToast("Anda sekarang dalam mode Tamu (Guest).");
  };

  const isSaved = (destId: number) =>
    saved.some((item) => item.destination_id === destId);

  const toggleSaveDestination = (dest: Destination, folderName = "Favorit") => {
    if (!user) {
      showToast("Silakan masuk akun untuk menyimpan destinasi.");
      return;
    }

    const exists = saved.some((s) => s.destination_id === dest.id);
    if (exists) {
      setSaved((prev) => prev.filter((s) => s.destination_id !== dest.id));
      showToast(`${dest.name} dihapus dari daftar simpan.`);
      return;
    }

    const newItem: SavedDestination = {
      id: Date.now(),
      destination_id: dest.id,
      destination: dest,
      folder_name: folderName,
      created_at: new Date().toISOString(),
    };
    setSaved((prev) => [newItem, ...prev]);

    const nextSavedCount = (user.saved_count ?? 0) + 1;
    const evalRes = evaluateUserLevel({
      ...user,
      saved_count: nextSavedCount,
    });
    setUser((prev) =>
      prev
        ? {
            ...prev,
            saved_count: nextSavedCount,
            level: evalRes.level,
            level_name: evalRes.name,
          }
        : null
    );
    showToast(
      `${dest.name} disimpan ke folder "${folderName}".`
    );
  };

  const activeTrip = trips.find((t) => t.status === "ongoing") ?? null;

  const startTrip = (dest: Destination) => {
    if (!user) {
      showToast("Silakan masuk akun untuk mencatat perjalanan.");
      return;
    }
    if (activeTrip) {
      showToast(`Selesaikan perjalanan aktif ke ${activeTrip.destination_name} terlebih dahulu.`);
      return;
    }
    const trip: Trip = {
      id: Date.now(),
      destination_id: dest.id,
      destination_name: dest.name,
      category_slug: dest.category.slug,
      start_lat: -6.9175,
      start_lng: 107.6191,
      distance_km: dest.distance_km ?? 5,
      status: "ongoing",
      started_at: new Date().toISOString(),
    };
    setTrips((prev) => [trip, ...prev]);
    showToast(`Perjalanan ke ${dest.name} dimulai!`);
  };

  const completeActiveTrip = (distanceKm: number) => {
    if (!activeTrip || !user) return;
    setTrips((prev) =>
      prev.map((t) =>
        t.id === activeTrip.id
          ? {
              ...t,
              status: "completed",
              distance_km: distanceKm,
              completed_at: new Date().toISOString(),
            }
          : t
      )
    );
    const next15 = (user.trips_15km_count ?? 0) + (distanceKm >= 15 ? 1 : 0);
    const next40 = (user.trips_40km_count ?? 0) + (distanceKm >= 40 ? 1 : 0);
    const evalRes = evaluateUserLevel({
      ...user,
      trips_15km_count: next15,
      trips_40km_count: next40,
    });
    setUser((prev) =>
      prev
        ? {
            ...prev,
            trips_15km_count: next15,
            trips_40km_count: next40,
            level: evalRes.level,
            level_name: evalRes.name,
          }
        : null
    );
    showToast(`Perjalanan selesai (${distanceKm.toFixed(1)} km)! Progres level diperbarui.`);
  };

  const updatePreferences = (slugs: CategorySlug[]) => {
    setPreferences(slugs);
    if (user) {
      setUser({ ...user, preferences: slugs.join(",") });
    }
    showToast("Preferensi Top 10 Rekomendasi diperbarui.");
  };

  return (
    <AppContext.Provider
      value={{
        theme,
        toggleTheme,
        user,
        loginAsUser,
        logout,
        saved,
        toggleSaveDestination,
        isSaved,
        trips,
        activeTrip,
        startTrip,
        completeActiveTrip,
        preferences,
        updatePreferences,
        toastMessage,
        showToast,
      }}
    >
      {children}
      {toastMessage && (
        <div
          role="status"
          className="fixed bottom-20 md:bottom-6 right-4 md:right-6 z-50 max-w-sm rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] px-4 py-3 text-sm font-medium text-[var(--text-primary)] shadow-xl backdrop-blur-md"
        >
          <div className="flex items-center gap-2.5">
            <span className="h-2.5 w-2.5 shrink-0 rounded-full bg-[#F75726]" />
            <span>{toastMessage}</span>
          </div>
        </div>
      )}
    </AppContext.Provider>
  );
}

export function useApp() {
  const ctx = useContext(AppContext);
  if (!ctx) throw new Error("useApp must be used inside AppProviders");
  return ctx;
}
