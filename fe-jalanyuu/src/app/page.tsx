"use client";

import React, { useCallback, useEffect, useMemo, useState } from "react";
import { Popover } from "@base-ui/react/popover";
import { Switch } from "@base-ui/react/switch";
import {
  IconAdjustmentsHorizontal,
  IconChevronDown,
  IconChevronUp,
  IconCrown,
  IconCurrentLocation,
  IconMapPin,
  IconMoon,
  IconRadar2,
  IconSearch,
  IconSparkles,
  IconSun,
  IconWorld,
} from "@tabler/icons-react";
import { AppShell } from "@/components/layout/AppShell";
import { CategoryChipBar } from "@/components/destinations/CategoryChipBar";
import { DestinationCard } from "@/components/destinations/DestinationCard";
import { LiveTimeMap } from "@/components/map/LiveTimeMap";
import { useApp } from "@/components/providers/AppProviders";
import {
  checkBackendGeofences,
  fetchCategories,
  fetchNearbyDestinations,
  fetchTop10Recommendations,
  fetchTop5Rating,
  reverseGeocodeBackend,
} from "@/lib/api";
import { DEFAULT_CATEGORIES } from "@/lib/categories";
import {
  checkGeofence,
  DEFAULT_GEOFENCE_RADIUS_M,
  geocodeAddress,
  haversineKm,
  reverseGeocode,
} from "@/lib/geo";
import type {
  BackendGeofenceCheckSummary,
  Category,
  Destination,
} from "@/lib/types";

const FALLBACK_CENTER: [number, number] = [107.6191, -6.9175];

export default function ExplorePage() {
  const { theme, toggleTheme, preferences, showToast } = useApp();
  const [categories, setCategories] = useState<Category[]>(DEFAULT_CATEGORIES);
  const [destinations, setDestinations] = useState<Destination[]>([]);
  const [top5FromApi, setTop5FromApi] = useState<Destination[]>([]);
  const [recommendationsFromApi, setRecommendationsFromApi] = useState<
    Destination[]
  >([]);
  const [selectedCategory, setSelectedCategory] = useState<string>("all");
  const [query, setQuery] = useState("");
  const [maxDistanceKm, setMaxDistanceKm] = useState<number>(25);
  const [minRating, setMinRating] = useState<number>(0);
  const [isOpenNow, setIsOpenNow] = useState<boolean>(false);
  const [gpsStatus, setGpsStatus] = useState<
    "locating" | "active" | "denied" | "unavailable"
  >("locating");
  const [flyToCenter, setFlyToCenter] = useState<[number, number]>(
    FALLBACK_CENTER
  );
  const [queryCenter, setQueryCenter] = useState<[number, number]>(
    FALLBACK_CENTER
  );
  const [viewportRadiusKm, setViewportRadiusKm] = useState<number | null>(null);
  const [exploreAllAreas, setExploreAllAreas] = useState<boolean>(false);
  const [userPosition, setUserPosition] = useState<[number, number] | null>(
    null
  );
  const [areaLabel, setAreaLabel] = useState<string>(
    "Mendeteksi lokasi GPS..."
  );
  const [backendGeofenceSummary, setBackendGeofenceSummary] =
    useState<BackendGeofenceCheckSummary | null>(null);
  const [selectedDest, setSelectedDest] = useState<Destination | null>(null);
  const [mobileSheetExpanded, setMobileSheetExpanded] = useState(false);

  const requestGpsLocation = useCallback(
    (silent = false) => {
      if (typeof navigator === "undefined" || !navigator.geolocation) {
        setGpsStatus("unavailable");
        setUserPosition((prev) => prev ?? FALLBACK_CENTER);
        setFlyToCenter((prev) => prev ?? FALLBACK_CENTER);
        setQueryCenter((prev) => prev ?? FALLBACK_CENTER);
        if (!silent) {
          showToast(
            "Browser tidak mendukung geolokasi GPS. Menampilkan area default."
          );
        }
        return;
      }

      setGpsStatus("locating");
      navigator.geolocation.getCurrentPosition(
        (pos) => {
          const coords: [number, number] = [
            pos.coords.longitude,
            pos.coords.latitude,
          ];
          setUserPosition(coords);
          setFlyToCenter(coords);
          setQueryCenter(coords);
          setViewportRadiusKm(null);
          setExploreAllAreas(false);
          setGpsStatus("active");
          if (!silent) {
            showToast("Live Time Maps & Geofence dipusatkan ke GPS Anda.");
          }
        },
        () => {
          setGpsStatus("denied");
          setUserPosition((prev) => prev ?? FALLBACK_CENTER);
          setFlyToCenter((prev) => prev ?? FALLBACK_CENTER);
          setQueryCenter((prev) => prev ?? FALLBACK_CENTER);
          if (!silent) {
            showToast(
              "Izin lokasi GPS ditolak. Aktifkan izin lokasi untuk geofencing akurat."
            );
          }
        },
        { enableHighAccuracy: true, timeout: 10000, maximumAge: 60000 }
      );
    },
    [showToast]
  );

  useEffect(() => {
    fetchCategories().then(setCategories);
  }, []);

  // Automatically request GPS location when app opens
  useEffect(() => {
    const timer = window.setTimeout(() => {
      requestGpsLocation(true);
    }, 0);
    return () => window.clearTimeout(timer);
  }, [requestGpsLocation]);

  const isExploringOutsideGps = useMemo(() => {
    if (exploreAllAreas) return true;
    if (!userPosition) return false;
    return (
      haversineKm(
        userPosition[1],
        userPosition[0],
        queryCenter[1],
        queryCenter[0]
      ) > maxDistanceKm
    );
  }, [exploreAllAreas, userPosition, queryCenter, maxDistanceKm]);

  const effectiveMaxDistanceKm = useMemo(() => {
    if (exploreAllAreas || query.trim().length > 0) return undefined;
    if (viewportRadiusKm !== null && isExploringOutsideGps) {
      return Math.max(maxDistanceKm, viewportRadiusKm);
    }
    return maxDistanceKm;
  }, [
    exploreAllAreas,
    query,
    viewportRadiusKm,
    isExploringOutsideGps,
    maxDistanceKm,
  ]);

  const handleMapAreaChange = useCallback(
    (area: { center: [number, number]; radiusKm: number }) => {
      setQueryCenter(area.center);
      setViewportRadiusKm(area.radiusKm);
    },
    []
  );

  useEffect(() => {
    if (gpsStatus === "locating") return;
    let active = true;
    reverseGeocodeBackend(queryCenter[1], queryCenter[0]).then((beGeo) => {
      if (!active) return;
      if (beGeo) {
        setAreaLabel(beGeo.address);
        return;
      }
      reverseGeocode(queryCenter[1], queryCenter[0]).then((geo) => {
        if (active) setAreaLabel(geo.address);
      });
    });
    return () => {
      active = false;
    };
  }, [queryCenter, gpsStatus]);

  const geofenceStatus = useMemo(() => {
    if (!selectedDest || !userPosition) return null;
    return checkGeofence(
      userPosition[1],
      userPosition[0],
      selectedDest,
      DEFAULT_GEOFENCE_RADIUS_M
    );
  }, [selectedDest, userPosition]);

  useEffect(() => {
    if (gpsStatus === "locating" || !userPosition) return;
    let active = true;
    checkBackendGeofences(
      userPosition[1],
      userPosition[0],
      maxDistanceKm * 1000
    ).then((summary) => {
      if (active) setBackendGeofenceSummary(summary);
    });
    return () => {
      active = false;
    };
  }, [userPosition, maxDistanceKm, gpsStatus]);

  useEffect(() => {
    if (gpsStatus === "locating") return;
    let active = true;
    const lat = queryCenter[1];
    const lng = queryCenter[0];

    fetchNearbyDestinations({
      lat,
      lng,
      category: selectedCategory,
      q: query,
      maxDistanceKm: effectiveMaxDistanceKm,
      minRating,
      isOpenNow,
    }).then((list) => {
      if (active) setDestinations(list);
    });

    fetchTop5Rating({
      lat,
      lng,
      radiusKm: exploreAllAreas
        ? 20000
        : (effectiveMaxDistanceKm ?? maxDistanceKm),
      category: selectedCategory,
    }).then((list) => {
      if (active) setTop5FromApi(list);
    });

    fetchTop10Recommendations({
      lat,
      lng,
      preferences,
    }).then((list) => {
      if (active) setRecommendationsFromApi(list);
    });

    return () => {
      active = false;
    };
  }, [
    queryCenter,
    selectedCategory,
    query,
    effectiveMaxDistanceKm,
    exploreAllAreas,
    maxDistanceKm,
    minRating,
    isOpenNow,
    preferences,
    gpsStatus,
  ]);

  const insideGeofenceDestIds = useMemo(() => {
    const ids = new Set<number>();
    backendGeofenceSummary?.inside_geofences?.forEach((item) => {
      if (item.geofence.destination_id) {
        ids.add(item.geofence.destination_id);
      }
    });
    return ids;
  }, [backendGeofenceSummary]);

  const top5Rating = useMemo(() => {
    const source = top5FromApi.length > 0 ? top5FromApi : destinations;
    return [...source]
      .filter((d) => (!isOpenNow || d.is_open) && d.avg_rating >= minRating)
      .sort((a, b) => b.avg_rating - a.avg_rating || b.review_count - a.review_count)
      .slice(0, 5);
  }, [top5FromApi, destinations, isOpenNow, minRating]);

  const top10Recommendations = useMemo(() => {
    const source =
      recommendationsFromApi.length > 0 ? recommendationsFromApi : destinations;
    const qLower = query.trim().toLowerCase();

    return source
      .filter((d) => {
        if (
          selectedCategory !== "all" &&
          d.category?.slug !== selectedCategory
        ) {
          return false;
        }
        if (isOpenNow && !d.is_open) return false;
        if (minRating > 0 && d.avg_rating < minRating) return false;
        if (
          effectiveMaxDistanceKm !== undefined &&
          effectiveMaxDistanceKm > 0 &&
          d.distance_km !== undefined &&
          d.distance_km > effectiveMaxDistanceKm
        ) {
          return false;
        }
        if (qLower) {
          const hay =
            `${d.name} ${d.city} ${d.category?.name ?? ""} ${d.description}`.toLowerCase();
          if (!hay.includes(qLower)) return false;
        }
        return true;
      })
      .map((d) => {
        const insideGeofence = insideGeofenceDestIds.has(d.id);
        const prefMatch = preferences.includes(d.category?.slug ?? "");
        const dist = d.distance_km ?? 5;
        const baseScore =
          d.match_score ??
          d.avg_rating * 10.0 + 30.0 / (1.0 + dist / 10.0) + (prefMatch ? 25 : 0);
        const finalScore = Number(
          (baseScore + (insideGeofence ? 15 : 0)).toFixed(1)
        );

        const reasons: string[] = [];
        if (insideGeofence) reasons.push("Di Dalam Geofence");
        if (prefMatch) reasons.push("Sesuai Minat");
        if (d.avg_rating >= 4.7) reasons.push("Rating Tinggi");
        if (dist <= 5) reasons.push("Dekat");

        return {
          ...d,
          match_score: finalScore,
          match_reasons: reasons,
        };
      })
      .sort((a, b) => (b.match_score ?? 0) - (a.match_score ?? 0))
      .slice(0, 10);
  }, [
    recommendationsFromApi,
    destinations,
    selectedCategory,
    query,
    effectiveMaxDistanceKm,
    minRating,
    isOpenNow,
    preferences,
    insideGeofenceDestIds,
  ]);

  const handleRequestLocation = () => {
    requestGpsLocation(false);
  };

  const handleGeocodeJump = async () => {
    if (!query.trim()) return;
    const results = await geocodeAddress(query);
    if (results.length === 0) {
      showToast(`Lokasi "${query}" tidak ditemukan via Geocoding.`);
      return;
    }
    const first = results[0];
    const nextCoords: [number, number] = [first.longitude, first.latitude];
    setFlyToCenter(nextCoords);
    setQueryCenter(nextCoords);
    setViewportRadiusKm(null);
    setAreaLabel(first.address);
    showToast(`Peta dipindahkan ke ${first.city}`);
  };

  const FilterPopover = (
    <Popover.Root>
      <Popover.Trigger className="flex h-10 shrink-0 items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 text-xs font-bold text-[var(--text-primary)] hover:border-[#F75726] cursor-pointer">
        <IconAdjustmentsHorizontal size={16} className="text-[#F75726]" />
        <span className="hidden sm:inline">Filter</span>
      </Popover.Trigger>
      <Popover.Portal>
        <Popover.Positioner side="bottom" align="end" sideOffset={8}>
          <Popover.Popup className="z-50 w-72 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] p-4 shadow-2xl">
            <h3 className="text-sm font-bold text-[var(--text-primary)]">
              Pencarian Terupdate
            </h3>
            <p className="mt-0.5 text-xs text-[var(--text-secondary)]">
              Saring jarak, rating minimal, dan status buka.
            </p>

            <div className="mt-4 space-y-4">
              <div className="flex items-center justify-between gap-2 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] px-3 py-2.5">
                <div className="min-w-0">
                  <span className="block text-xs font-semibold">
                    Jelajahi Semua Area
                  </span>
                  <span className="block text-[10px] text-[var(--text-secondary)]">
                    Lihat destinasi di luar jangkauan GPS
                  </span>
                </div>
                <Switch.Root
                  checked={exploreAllAreas}
                  onCheckedChange={setExploreAllAreas}
                  className={`relative inline-flex h-6 w-11 shrink-0 items-center rounded-full transition-colors cursor-pointer ${
                    exploreAllAreas ? "bg-[#F75726]" : "bg-slate-400/40"
                  }`}
                >
                  <Switch.Thumb
                    className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                      exploreAllAreas ? "translate-x-6" : "translate-x-1"
                    }`}
                  />
                </Switch.Root>
              </div>

              <div className={exploreAllAreas ? "opacity-45" : ""}>
                <div className="flex justify-between text-xs font-semibold">
                  <span>Radius Geofence</span>
                  <span className="text-[#F75726]">
                    {exploreAllAreas ? "Semua Area" : `${maxDistanceKm} km`}
                  </span>
                </div>
                <input
                  type="range"
                  min={1}
                  max={50}
                  disabled={exploreAllAreas}
                  value={maxDistanceKm}
                  onChange={(e) => setMaxDistanceKm(Number(e.target.value))}
                  className="mt-1.5 w-full accent-[#F75726] disabled:cursor-not-allowed"
                />
              </div>

              <div>
                <span className="block text-xs font-semibold mb-1.5">
                  Penilaian Minimal
                </span>
                <div className="grid grid-cols-4 gap-1.5">
                  {[0, 4.0, 4.5, 4.8].map((r) => (
                    <button
                      key={r}
                      type="button"
                      onClick={() => setMinRating(r)}
                      className={`rounded-lg py-1.5 text-xs font-bold border cursor-pointer ${
                        minRating === r
                          ? "bg-[#F75726] text-white border-[#F75726]"
                          : "bg-[var(--bg-surface)] border-[var(--border-subtle)]"
                      }`}
                    >
                      {r === 0 ? "Semua" : `${r}+`}
                    </button>
                  ))}
                </div>
              </div>

              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold">
                  Hanya yang Buka Sekarang
                </span>
                <Switch.Root
                  checked={isOpenNow}
                  onCheckedChange={setIsOpenNow}
                  className={`relative inline-flex h-6 w-11 items-center rounded-full transition-colors cursor-pointer ${
                    isOpenNow ? "bg-[#F75726]" : "bg-slate-400/40"
                  }`}
                >
                  <Switch.Thumb
                    className={`inline-block h-4 w-4 transform rounded-full bg-white transition-transform ${
                      isOpenNow ? "translate-x-6" : "translate-x-1"
                    }`}
                  />
                </Switch.Root>
              </div>
            </div>
          </Popover.Popup>
        </Popover.Positioner>
      </Popover.Portal>
    </Popover.Root>
  );

  return (
    <AppShell fullBleed>
      <div className="relative flex h-full w-full flex-col md:flex-row overflow-hidden">
        {/* DESKTOP (420px) & TABLET (360px) EXPLORER PANEL */}
        <section className="hidden md:flex md:w-[360px] lg:w-[420px] shrink-0 flex-col border-r border-[var(--border-subtle)] bg-[var(--bg-canvas)] h-full overflow-hidden z-10">
          {/* Search + City Fallback + Filter */}
          <div className="p-4 space-y-3 border-b border-[var(--border-subtle)] bg-[var(--bg-surface)]">
            <div className="flex items-center gap-2">
              <div className="relative flex-1">
                <IconSearch
                  size={17}
                  className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]"
                />
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      handleGeocodeJump();
                    }
                  }}
                  placeholder="Cari destinasi atau alamat (Enter: Geocode)..."
                  className="h-10 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-elevated)] pl-9 pr-3 text-sm text-[var(--text-primary)] placeholder:text-[var(--text-secondary)] focus:border-[#F75726] focus:outline-none"
                />
              </div>
              {FilterPopover}
            </div>

            <div className="flex items-center justify-between gap-2 text-xs">
              <div className="flex min-w-0 items-center gap-1.5 text-[var(--text-secondary)]">
                <span
                  className={`h-2 w-2 shrink-0 rounded-full ${
                    gpsStatus === "locating"
                      ? "bg-amber-500 animate-pulse"
                      : gpsStatus === "active"
                        ? "bg-emerald-500"
                        : "bg-slate-400"
                  }`}
                />
                <IconMapPin size={14} className="shrink-0 text-[#F75726]" />
                <span className="truncate font-semibold text-[var(--text-primary)]">
                  {areaLabel}
                </span>
              </div>
              <div className="flex shrink-0 items-center gap-1.5">
                {exploreAllAreas ? (
                  <span className="inline-flex items-center gap-1 rounded-lg bg-[#F75726]/12 px-2 py-0.5 text-[11px] font-bold text-[#F75726]">
                    <IconWorld size={12} />
                    Semua Area
                  </span>
                ) : isExploringOutsideGps ? (
                  <span className="inline-flex items-center gap-1 rounded-lg bg-amber-500/15 px-2 py-0.5 text-[11px] font-bold text-amber-700 dark:text-amber-300">
                    <IconWorld size={12} />
                    Jelajah Peta
                  </span>
                ) : (
                  <span className="inline-flex items-center gap-1 rounded-lg bg-blue-500/10 px-2 py-0.5 text-[11px] font-bold text-blue-600 dark:text-blue-300">
                    <IconRadar2 size={12} />
                    {maxDistanceKm} km
                  </span>
                )}
                <button
                  type="button"
                  onClick={handleRequestLocation}
                  title="Kembali ke posisi GPS saya"
                  aria-label="Kembali ke posisi GPS saya"
                  className="flex h-6 w-6 items-center justify-center rounded-lg border border-[var(--border-subtle)] bg-[var(--bg-elevated)] text-[#F75726] hover:border-[#F75726] cursor-pointer"
                >
                  <IconCurrentLocation size={13} />
                </button>
                <span className="font-semibold text-[var(--text-secondary)]">
                  {destinations.length} lokasi
                </span>
              </div>
            </div>

            <CategoryChipBar
              selectedSlug={selectedCategory}
              onSelect={setSelectedCategory}
              categories={categories}
            />
          </div>

          {/* Scrollable Top 5 & Top 10 Lists */}
          <div className="flex-1 overflow-y-auto p-4 space-y-6">
            <div>
              <div className="flex items-center justify-between mb-2.5">
                <h2 className="flex items-center gap-1.5 text-sm font-extrabold tracking-tight">
                  <span className="inline-flex h-6 w-6 items-center justify-center rounded-lg bg-[#FFFC2E] text-[#000452]">
                    <IconCrown size={14} stroke={2.5} />
                  </span>
                  Top 5 Rating Sekitar
                </h2>
                <span className="text-[11px] font-semibold text-[var(--text-secondary)]">
                  Nilai Tertinggi
                </span>
              </div>

              <div className="flex gap-3 overflow-x-auto pb-2">
                {top5Rating.map((dest) => (
                  <DestinationCard
                    key={`top5-${dest.id}`}
                    destination={dest}
                    compact
                    selected={selectedDest?.id === dest.id}
                    onSelect={(d) => {
                      const coords: [number, number] = [d.longitude, d.latitude];
                      setSelectedDest(d);
                      setFlyToCenter(coords);
                      setQueryCenter(coords);
                    }}
                  />
                ))}
              </div>
            </div>

            <div>
              <div className="flex items-center justify-between mb-2.5">
                <h2 className="flex items-center gap-1.5 text-sm font-extrabold tracking-tight">
                  <IconSparkles size={17} className="text-[#F75726]" />
                  Top 10 Rekomendasi Untukmu
                </h2>
                <span className="text-[11px] font-semibold text-[var(--text-secondary)]">
                  Minat & Jarak
                </span>
              </div>

              <div className="space-y-3">
                {gpsStatus === "locating" && destinations.length === 0 ? (
                  <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 text-center text-xs text-[var(--text-secondary)]">
                    Mendeteksi posisi GPS dan memuat destinasi di dalam geofence Anda...
                  </div>
                ) : top10Recommendations.length === 0 ? (
                  <div className="rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)] p-4 text-center text-xs text-[var(--text-secondary)] space-y-2.5">
                    <p>
                      Belum ada destinasi di dalam radius geofence{" "}
                      <span className="font-bold text-[#F75726]">
                        {maxDistanceKm} km
                      </span>
                      . Geser peta ke area lain atau tampilkan semua area di luar GPS.
                    </p>
                    <button
                      type="button"
                      onClick={() => setExploreAllAreas(true)}
                      className="inline-flex items-center gap-1.5 rounded-xl bg-[#F75726] px-3 py-1.5 text-xs font-bold text-white hover:opacity-95 cursor-pointer"
                    >
                      <IconWorld size={14} />
                      <span>Tampilkan Semua Area</span>
                    </button>
                  </div>
                ) : (
                  top10Recommendations.map((dest) => (
                    <DestinationCard
                      key={`rec-${dest.id}`}
                      destination={dest}
                      selected={selectedDest?.id === dest.id}
                      onSelect={(d) => {
                        const coords: [number, number] = [d.longitude, d.latitude];
                        setSelectedDest(d);
                        setFlyToCenter(coords);
                        setQueryCenter(coords);
                      }}
                    />
                  ))
                )}
              </div>
            </div>
          </div>
        </section>

        {/* INTERACTIVE MAPLIBRE GL JS CANVAS */}
        <section className="relative flex-1 h-full min-h-0">
          <LiveTimeMap
            destinations={destinations}
            selectedDestination={selectedDest}
            onSelectDestination={setSelectedDest}
            center={flyToCenter}
            onRequestLocation={handleRequestLocation}
            geofenceRadiusM={DEFAULT_GEOFENCE_RADIUS_M}
            geofenceStatus={geofenceStatus}
            areaLabel={areaLabel}
            userPosition={userPosition}
            userGeofenceRadiusM={maxDistanceKm * 1000}
            gpsStatus={gpsStatus}
            insideGeofences={backendGeofenceSummary?.inside_geofences ?? []}
            onMapAreaChange={handleMapAreaChange}
            isExploringOutsideGps={isExploringOutsideGps}
          />

          {/* MOBILE FLOATING SEARCH + CATEGORY CHIPS (< 768px) */}
          <div className="md:hidden absolute top-3 inset-x-3 z-20 space-y-2">
            <div className="flex items-center gap-2">
              <div className="relative flex-1">
                <IconSearch
                  size={16}
                  className="absolute left-3 top-1/2 -translate-y-1/2 text-[var(--text-secondary)]"
                />
                <input
                  type="search"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  onKeyDown={(e) => {
                    if (e.key === "Enter") {
                      e.preventDefault();
                      handleGeocodeJump();
                    }
                  }}
                  placeholder="Cari destinasi atau kota (Enter: Geocode)..."
                  className="h-10 w-full rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 pl-9 pr-3 text-sm shadow-lg backdrop-blur-md focus:border-[#F75726] focus:outline-none"
                />
              </div>
              {FilterPopover}
              <button
                type="button"
                onClick={toggleTheme}
                aria-label="Ubah tema"
                className="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 shadow-lg backdrop-blur-md"
              >
                {theme === "dark" ? (
                  <IconSun size={18} className="text-[#FFFC2E]" />
                ) : (
                  <IconMoon size={18} />
                )}
              </button>
            </div>

            <CategoryChipBar
              selectedSlug={selectedCategory}
              onSelect={setSelectedCategory}
              categories={categories}
            />
          </div>

          {/* MOBILE DRAGGABLE/EXPANDABLE BOTTOM SHEET (< 768px) */}
          <div
            className={`md:hidden fixed inset-x-0 bottom-16 z-30 rounded-t-3xl border-t border-[var(--border-subtle)] bg-[var(--bg-surface)] shadow-2xl transition-all duration-300 ${
              mobileSheetExpanded ? "h-[68vh]" : "h-44"
            } flex flex-col`}
          >
            <button
              type="button"
              onClick={() => setMobileSheetExpanded((v) => !v)}
              className="flex w-full flex-col items-center pt-2 pb-2 border-b border-[var(--border-subtle)]"
            >
              <span className="h-1 w-10 rounded-full bg-[var(--text-secondary)]/30 mb-1.5" />
              <div className="flex w-full items-center justify-between px-4">
                <span className="flex items-center gap-1.5 text-xs font-extrabold">
                  <span className="rounded bg-[#FFFC2E] px-1.5 py-0.5 text-[10px] text-[#000452]">
                    TOP 5 & 10
                  </span>
                  {destinations.length} Destinasi Sekitar
                </span>
                {mobileSheetExpanded ? (
                  <IconChevronDown size={16} />
                ) : (
                  <IconChevronUp size={16} />
                )}
              </div>
            </button>

            <div className="flex-1 overflow-y-auto p-3 space-y-3">
              {(mobileSheetExpanded ? top10Recommendations : top5Rating).map(
                (dest) => (
                  <DestinationCard
                    key={`mob-${dest.id}`}
                    destination={dest}
                    selected={selectedDest?.id === dest.id}
                    onSelect={(d) => {
                      const coords: [number, number] = [d.longitude, d.latitude];
                      setSelectedDest(d);
                      setFlyToCenter(coords);
                      setQueryCenter(coords);
                      setMobileSheetExpanded(false);
                    }}
                  />
                )
              )}
            </div>
          </div>
        </section>
      </div>
    </AppShell>
  );
}
