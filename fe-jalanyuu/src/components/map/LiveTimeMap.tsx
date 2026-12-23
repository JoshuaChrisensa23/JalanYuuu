"use client";

import React, { useEffect, useRef } from "react";
import Link from "next/link";
import {
  Map as MapLibreMap,
  Marker as MapLibreMarker,
  setWorkerUrl,
  type GeoJSONSource,
  type StyleSpecification,
} from "maplibre-gl";
import {
  IconArrowRight,
  IconClock,
  IconCompass,
  IconCurrentLocation,
  IconMapPin,
  IconMinus,
  IconPlus,
  IconRadar2,
  IconStarFilled,
  IconX,
} from "@tabler/icons-react";
import { getCategoryVisual } from "@/lib/categories";
import {
  createGeofenceCircleGeoJSON,
  DEFAULT_GEOFENCE_RADIUS_M,
  haversineKm,
  type GeofenceCheckResult,
  type GeofenceFeatureCollection,
} from "@/lib/geo";
import { useApp } from "@/components/providers/AppProviders";
import type { BackendGeofenceCheckItem, Destination } from "@/lib/types";

const MAP_STYLES = {
  light:
    process.env.NEXT_PUBLIC_MAP_LIGHT_STYLE ||
    "https://tiles.openfreemap.org/styles/positron",
  dark:
    process.env.NEXT_PUBLIC_MAP_DARK_STYLE ||
    "https://tiles.openfreemap.org/styles/fiord",
};

function createRasterFallbackStyle(mode: "light" | "dark"): StyleSpecification {
  const tileUrl =
    mode === "dark"
      ? "https://a.basemaps.cartocdn.com/dark_all/{z}/{x}/{y}@2x.png"
      : "https://a.basemaps.cartocdn.com/light_all/{z}/{x}/{y}@2x.png";

  return {
    version: 8,
    sources: {
      "raster-tiles": {
        type: "raster",
        tiles: [tileUrl],
        tileSize: 256,
        attribution: "© OpenStreetMap contributors © CARTO",
      },
    },
    layers: [
      {
        id: "raster-base-layer",
        type: "raster",
        source: "raster-tiles",
        minzoom: 0,
        maxzoom: 19,
      },
    ],
  };
}

// SVG inner paths for category icons so MapLibre HTML markers render crisp vector icons
const CATEGORY_SVG_PATHS: Record<string, string> = {
  alam: '<path d="M12 3l-4 7h3l-3 6h8l-3-6h3z"/><path d="M12 16v5"/>',
  kuliner: '<path d="M4 3v7a2 2 0 0 0 2 2h1v9"/><path d="M7 3v4"/><path d="M10 3v7a2 2 0 0 1-2 2"/><path d="M15 3v18"/><path d="M15 3a4 4 0 0 1 4 4v5h-4"/>',
  budaya: '<path d="M3 21h18"/><path d="M3 10h18"/><path d="M5 6l7-3l7 3"/><path d="M4 10v11"/><path d="M20 10v11"/><path d="M8 14v3"/><path d="M12 14v3"/><path d="M16 14v3"/>',
  keluarga: '<circle cx="9" cy="7" r="3"/><circle cx="16" cy="9" r="2.5"/><path d="M3 20v-2a4 4 0 0 1 4-4h4a4 4 0 0 1 4 4v2"/><path d="M16 14a3.5 3.5 0 0 1 3.5 3.5V20"/>',
  "spot-foto": '<path d="M5 7h2l2-2h6l2 2h2a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9a2 2 0 0 1 2-2z"/><circle cx="12" cy="13" r="3"/>',
  cafe: '<path d="M3 14h14v2a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4v-2z"/><path d="M17 14h2a2 2 0 0 1 0 4h-2"/><path d="M6 4v3"/><path d="M10 4v3"/><path d="M14 4v3"/>',
  hotel: '<path d="M3 7v11"/><path d="M21 11v7"/><path d="M3 14h18"/><path d="M7 10a2 2 0 1 0 0-4a2 2 0 0 0 0 4z"/><path d="M11 10h8a2 2 0 0 1 2 2v2H11v-4z"/>',
  restoran: '<path d="M6 13.87A4 4 0 0 1 7.41 6a5.11 5.11 0 0 1 1.05-1.54a5 5 0 0 1 7.08 0A5.11 5.11 0 0 1 16.59 6A4 4 0 0 1 18 13.87V21H6Z"/><line x1="6" y1="17" x2="18" y2="17"/>',
};

export function LiveTimeMap({
  destinations,
  selectedDestination,
  onSelectDestination,
  center,
  onRequestLocation,
  geofenceRadiusM = DEFAULT_GEOFENCE_RADIUS_M,
  geofenceStatus = null,
  areaLabel,
  userPosition = null,
  userGeofenceRadiusM = 25000,
  gpsStatus = "active",
  insideGeofences = [],
  onMapAreaChange,
  isExploringOutsideGps = false,
}: {
  destinations: Destination[];
  selectedDestination: Destination | null;
  onSelectDestination: (dest: Destination | null) => void;
  center: [number, number]; // [lng, lat]
  onRequestLocation: () => void;
  geofenceRadiusM?: number;
  geofenceStatus?: GeofenceCheckResult | null;
  areaLabel?: string;
  userPosition?: [number, number] | null;
  userGeofenceRadiusM?: number;
  gpsStatus?: "locating" | "active" | "denied" | "unavailable";
  insideGeofences?: BackendGeofenceCheckItem[];
  onMapAreaChange?: (area: { center: [number, number]; radiusKm: number }) => void;
  isExploringOutsideGps?: boolean;
}) {
  const { theme } = useApp();
  const containerRef = useRef<HTMLDivElement | null>(null);
  const mapRef = useRef<MapLibreMap | null>(null);
  const markersRef = useRef<MapLibreMarker[]>([]);
  const userMarkerRef = useRef<MapLibreMarker | null>(null);
  const onMapAreaChangeRef = useRef(onMapAreaChange);
  const panDebounceRef = useRef<number | null>(null);
  const prevThemeRef = useRef(theme);
  const fallbackAppliedRef = useRef(false);

  useEffect(() => {
    onMapAreaChangeRef.current = onMapAreaChange;
  }, [onMapAreaChange]);

  useEffect(() => {
    const container = containerRef.current;
    if (!container) return;

    setWorkerUrl("/maplibre-gl-worker.mjs");
    fallbackAppliedRef.current = false;
    const map = new MapLibreMap({
      container,
      style: theme === "dark" ? MAP_STYLES.dark : MAP_STYLES.light,
      center,
      zoom: 11.5,
      attributionControl: false,
    });

    map.on("load", () => {
      map.resize();
    });

    map.on("error", () => {
      if (!fallbackAppliedRef.current) {
        fallbackAppliedRef.current = true;
        map.setStyle(createRasterFallbackStyle(theme));
      }
    });

    const resizeObserver = new ResizeObserver(() => {
      map.resize();
    });
    resizeObserver.observe(container);

    const handleUserViewportChange = (e: { originalEvent?: unknown }) => {
      if (!e.originalEvent) return;
      if (panDebounceRef.current !== null) {
        window.clearTimeout(panDebounceRef.current);
      }
      panDebounceRef.current = window.setTimeout(() => {
        const c = map.getCenter();
        const bounds = map.getBounds();
        const ne = bounds.getNorthEast();
        const visibleRadiusKm = Math.min(
          250,
          Math.max(2, Math.ceil(haversineKm(c.lat, c.lng, ne.lat, ne.lng)))
        );
        onMapAreaChangeRef.current?.({
          center: [c.lng, c.lat],
          radiusKm: visibleRadiusKm,
        });
      }, 300);
    };

    map.on("dragend", handleUserViewportChange);
    map.on("zoomend", handleUserViewportChange);

    mapRef.current = map;

    return () => {
      if (panDebounceRef.current !== null) {
        window.clearTimeout(panDebounceRef.current);
        panDebounceRef.current = null;
      }
      resizeObserver.disconnect();
      markersRef.current.forEach((m) => m.remove());
      markersRef.current = [];
      userMarkerRef.current?.remove();
      userMarkerRef.current = null;
      map.remove();
      mapRef.current = null;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Switch map style on theme change
  useEffect(() => {
    if (prevThemeRef.current === theme) return;
    prevThemeRef.current = theme;
    const map = mapRef.current;
    if (!map) return;
    fallbackAppliedRef.current = false;
    map.setStyle(theme === "dark" ? MAP_STYLES.dark : MAP_STYLES.light);
  }, [theme]);

  // Recenter when center prop updates
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;
    map.flyTo({ center, zoom: 12, duration: 900 });
  }, [center]);

  // Render Geofence Circle GeoJSON on MapLibre for selected destination
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    const emptyGeoJSON: GeofenceFeatureCollection = {
      type: "FeatureCollection",
      features: [],
    };
    const data = selectedDestination
      ? createGeofenceCircleGeoJSON(
          selectedDestination.longitude,
          selectedDestination.latitude,
          geofenceRadiusM
        )
      : emptyGeoJSON;

    const syncGeofenceLayer = () => {
      const existing = map.getSource("jy-geofence-source") as
        | GeoJSONSource
        | undefined;
      if (existing) {
        existing.setData(data);
        return;
      }
      if (!map.isStyleLoaded()) return;
      map.addSource("jy-geofence-source", {
        type: "geojson",
        data,
      });
      map.addLayer({
        id: "jy-geofence-fill",
        type: "fill",
        source: "jy-geofence-source",
        paint: {
          "fill-color": "#F75726",
          "fill-opacity": 0.16,
        },
      });
      map.addLayer({
        id: "jy-geofence-outline",
        type: "line",
        source: "jy-geofence-source",
        paint: {
          "line-color": "#F75726",
          "line-width": 2,
          "line-dasharray": [3, 2],
        },
      });
    };

    if (map.isStyleLoaded()) {
      syncGeofenceLayer();
    } else {
      map.once("styledata", syncGeofenceLayer);
    }
  }, [selectedDestination, geofenceRadiusM, theme]);

  // Render live user GPS marker & active user geofence boundary
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    userMarkerRef.current?.remove();
    userMarkerRef.current = null;

    if (userPosition) {
      const el = document.createElement("div");
      el.setAttribute("aria-label", "Posisi GPS Anda");
      el.className = "relative flex items-center justify-center";
      el.style.width = "26px";
      el.style.height = "26px";
      el.innerHTML = `
        <span class="jy-pin-pulse absolute inset-0 rounded-full bg-blue-500/50"></span>
        <span style="
          width:14px;
          height:14px;
          border-radius:9999px;
          background:#2563EB;
          border:2.5px solid #FFFFFF;
          box-shadow:0 2px 10px rgba(37,99,235,0.55);
          position:relative;
          z-index:2;
        "></span>
      `;
      userMarkerRef.current = new MapLibreMarker({
        element: el,
        anchor: "center",
      })
        .setLngLat(userPosition)
        .addTo(map);
    }

    const emptyGeoJSON: GeofenceFeatureCollection = {
      type: "FeatureCollection",
      features: [],
    };
    const userFenceData = userPosition
      ? createGeofenceCircleGeoJSON(
          userPosition[0],
          userPosition[1],
          userGeofenceRadiusM
        )
      : emptyGeoJSON;

    const syncUserGeofenceLayer = () => {
      const existing = map.getSource("jy-user-geofence-source") as
        | GeoJSONSource
        | undefined;
      if (existing) {
        existing.setData(userFenceData);
        return;
      }
      if (!map.isStyleLoaded()) return;
      map.addSource("jy-user-geofence-source", {
        type: "geojson",
        data: userFenceData,
      });
      map.addLayer({
        id: "jy-user-geofence-fill",
        type: "fill",
        source: "jy-user-geofence-source",
        paint: {
          "fill-color": "#3B82F6",
          "fill-opacity": 0.08,
        },
      });
      map.addLayer({
        id: "jy-user-geofence-outline",
        type: "line",
        source: "jy-user-geofence-source",
        paint: {
          "line-color": "#3B82F6",
          "line-width": 1.75,
          "line-dasharray": [4, 3],
        },
      });
    };

    if (map.isStyleLoaded()) {
      syncUserGeofenceLayer();
    } else {
      map.once("styledata", syncUserGeofenceLayer);
    }
  }, [userPosition, userGeofenceRadiusM, theme]);

  // Render category point-location pins
  useEffect(() => {
    const map = mapRef.current;
    if (!map) return;

    markersRef.current.forEach((m) => m.remove());
    markersRef.current = [];

    destinations.forEach((dest) => {
      const slug = dest.category?.slug;
      const visual = getCategoryVisual(slug);
      const isSelected = selectedDestination?.id === dest.id;
      const svgInner =
        (slug && CATEGORY_SVG_PATHS[slug]) ||
        '<circle cx="12" cy="12" r="4"/>';

      const el = document.createElement("button");
      el.type = "button";
      el.setAttribute(
        "aria-label",
        `${dest.name} (${dest.category?.name || visual.name})`
      );
      el.className = "relative flex items-center justify-center cursor-pointer focus:outline-none";
      el.style.width = isSelected ? "46px" : "38px";
      el.style.height = isSelected ? "46px" : "38px";
      el.style.opacity = dest.is_open ? "1" : "0.72";

      el.innerHTML = `
        ${
          isSelected
            ? `<span class="jy-pin-pulse absolute inset-0 rounded-full bg-[#F75726]"></span>`
            : ""
        }
        <span style="
          display:flex;
          align-items:center;
          justify-content:center;
          width:${isSelected ? 40 : 34}px;
          height:${isSelected ? 40 : 34}px;
          border-radius:9999px 9999px 9999px 4px;
          transform:rotate(-45deg);
          background:${visual.color};
          border:2.5px solid ${isSelected ? "#F75726" : "var(--pin-border)"};
          box-shadow:0 6px 16px rgba(0,4,82,0.28);
          transition:transform 0.2s ease;
        ">
          <svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="#FFFFFF" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" style="transform:rotate(45deg)">
            ${svgInner}
          </svg>
        </span>
        ${
          dest.is_top5
            ? `<span style="
                position:absolute;
                top:-4px;
                right:-2px;
                width:16px;
                height:16px;
                border-radius:9999px;
                background:#FFFC2E;
                color:#000452;
                font-size:9px;
                font-weight:900;
                display:flex;
                align-items:center;
                justify-content:center;
                border:1.5px solid #000452;
              ">★</span>`
            : ""
        }
        <span style="
          position:absolute;
          bottom:1px;
          left:1px;
          width:9px;
          height:9px;
          border-radius:9999px;
          background:${dest.is_open ? "#22C55E" : "#64748B"};
          border:1.5px solid #FFFFFF;
        "></span>
      `;

      el.addEventListener("click", (e) => {
        e.stopPropagation();
        onSelectDestination(dest);
        map.flyTo({
          center: [dest.longitude, dest.latitude],
          zoom: Math.max(map.getZoom(), 13),
          duration: 600,
        });
      });

      const marker = new MapLibreMarker({ element: el, anchor: "bottom" })
        .setLngLat([dest.longitude, dest.latitude])
        .addTo(map);

      markersRef.current.push(marker);
    });
  }, [destinations, selectedDestination, onSelectDestination]);

  return (
    <div className="relative h-full w-full overflow-hidden bg-[var(--bg-canvas)]">
      <div
        ref={containerRef}
        style={{ position: "absolute", inset: 0, width: "100%", height: "100%" }}
      />

      {/* Geocoding Area & Geofence Status Overlay */}
      {(areaLabel || geofenceStatus || insideGeofences.length > 0) && (
        <div className="hidden md:flex flex-wrap items-center gap-2 absolute bottom-4 left-3 md:left-4 z-10 max-w-lg">
          {areaLabel && (
            <div className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 px-3 py-1.5 text-xs font-bold shadow-md backdrop-blur-md">
              <span
                className={`h-2 w-2 shrink-0 rounded-full ${
                  gpsStatus === "locating"
                    ? "bg-amber-500 animate-pulse"
                    : gpsStatus === "active"
                      ? "bg-emerald-500 animate-pulse"
                      : "bg-slate-400"
                }`}
              />
              <IconMapPin size={14} className="text-[#F75726] shrink-0" />
              <span className="truncate">{areaLabel}</span>
            </div>
          )}
          {isExploringOutsideGps && (
            <div className="inline-flex items-center gap-1.5 rounded-xl border border-amber-500/40 bg-amber-500/15 px-3 py-1.5 text-xs font-bold text-amber-800 dark:text-amber-300 shadow-md backdrop-blur-md">
              <IconMapPin size={14} className="text-amber-600 dark:text-amber-400 shrink-0" />
              <span className="truncate">Menjelajah area di luar GPS</span>
            </div>
          )}
          {insideGeofences.length > 0 && (
            <div className="inline-flex items-center gap-1.5 rounded-xl border border-blue-500/40 bg-blue-500/15 px-3 py-1.5 text-xs font-bold text-blue-700 dark:text-blue-300 shadow-md backdrop-blur-md">
              <IconRadar2 size={14} className="text-blue-500 shrink-0" />
              <span className="truncate">
                Zona Geofence: {insideGeofences[0].geofence.name}
              </span>
            </div>
          )}
          {geofenceStatus && (
            <div
              className={`inline-flex items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-bold shadow-md backdrop-blur-md ${
                geofenceStatus.inside
                  ? "border-emerald-500/40 bg-emerald-500/15 text-emerald-700 dark:text-emerald-300"
                  : "border-[#F75726]/40 bg-[var(--bg-surface)]/95 text-[var(--text-primary)]"
              }`}
            >
              <IconRadar2 size={14} className="text-[#F75726] shrink-0" />
              <span className="truncate">
                {geofenceStatus.inside
                  ? `Di dalam Geofence (${geofenceStatus.distanceMeters}m / ${geofenceStatus.radiusMeters}m)`
                  : `Geofence ${geofenceStatus.radiusMeters}m • Jarak ${(
                      geofenceStatus.distanceMeters / 1000
                    ).toFixed(2)} km`}
              </span>
            </div>
          )}
        </div>
      )}

      {/* Bottom-right Horizontal Controls: Lokasi Saya, Zoom, Kompas */}
      <div className="absolute bottom-48 md:bottom-4 right-3 md:right-4 z-10 flex items-center gap-2">
        <button
          type="button"
          onClick={onRequestLocation}
          className="flex h-9 items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 px-3 text-xs font-bold text-[var(--text-primary)] shadow-lg backdrop-blur-md hover:border-[#F75726] cursor-pointer"
        >
          <IconCurrentLocation size={16} className="text-[#F75726]" />
          <span className="hidden sm:inline">Lokasi Saya</span>
        </button>

        <div className="flex items-center gap-1.5 rounded-xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 p-1 shadow-lg backdrop-blur-md">
          <button
            type="button"
            aria-label="Perbesar peta"
            onClick={() => mapRef.current?.zoomIn({ duration: 250 })}
            className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] hover:text-[#F75726] cursor-pointer"
          >
            <IconPlus size={16} stroke={2.2} />
          </button>
          <button
            type="button"
            aria-label="Perkecil peta"
            onClick={() => mapRef.current?.zoomOut({ duration: 250 })}
            className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] hover:text-[#F75726] cursor-pointer"
          >
            <IconMinus size={16} stroke={2.2} />
          </button>
          <button
            type="button"
            aria-label="Reset arah kompas ke utara"
            onClick={() => mapRef.current?.resetNorthPitch({ duration: 400 })}
            className="flex h-7 w-7 items-center justify-center rounded-lg text-[var(--text-primary)] hover:bg-[var(--bg-elevated)] hover:text-[#F75726] cursor-pointer"
          >
            <IconCompass size={16} stroke={2} />
          </button>
        </div>
      </div>

      {/* Selected Pin Floating Preview Card */}
      {selectedDestination && (
        <div className="absolute bottom-20 md:bottom-16 left-4 right-4 md:left-auto md:right-4 md:w-80 z-20 rounded-2xl border border-[var(--border-subtle)] bg-[var(--bg-surface)]/95 p-3.5 shadow-2xl backdrop-blur-md">
          <button
            type="button"
            aria-label="Tutup preview"
            onClick={() => onSelectDestination(null)}
            className="absolute top-2.5 right-2.5 rounded-lg p-1 text-[var(--text-secondary)] hover:bg-[var(--bg-elevated)] cursor-pointer"
          >
            <IconX size={15} />
          </button>

          <div className="flex items-start gap-3 pr-5">
            {selectedDestination.cover_url && (
              <img
                src={selectedDestination.cover_url}
                alt={selectedDestination.name}
                className="h-16 w-16 shrink-0 rounded-xl object-cover"
              />
            )}
            <div className="min-w-0 flex-1">
              <span
                className="inline-block rounded-full px-2 py-0.5 text-[10px] font-bold text-white"
                style={{
                  backgroundColor: getCategoryVisual(
                    selectedDestination.category?.slug
                  ).color,
                }}
              >
                {selectedDestination.category?.name || "Destinasi"}
              </span>
              <h4 className="mt-1 truncate text-sm font-bold">
                {selectedDestination.name}
              </h4>
              <div className="mt-1 flex items-center gap-2 text-xs text-[var(--text-secondary)]">
                <span className="inline-flex items-center gap-0.5 rounded bg-[#FFFC2E] px-1.5 py-0.5 font-extrabold text-[#000452]">
                  <IconStarFilled size={10} />
                  {selectedDestination.avg_rating.toFixed(1)}
                </span>
                <span className="inline-flex items-center gap-1">
                  <IconClock size={12} />
                  {selectedDestination.is_open ? "Buka" : "Tutup"}
                </span>
                {selectedDestination.travel_minutes && (
                  <span>• {selectedDestination.travel_minutes} mnt</span>
                )}
              </div>
            </div>
          </div>

          <Link
            href={`/destinations/${selectedDestination.id}`}
            className="mt-3 flex w-full items-center justify-center gap-1.5 rounded-xl bg-[#F75726] py-2 text-xs font-bold text-white hover:opacity-95"
          >
            <span>Lihat Detail & Gallery Wisata</span>
            <IconArrowRight size={14} />
          </Link>
        </div>
      )}
    </div>
  );
}
