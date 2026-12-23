import type {
  BackendGeofenceCheckSummary,
  Category,
  Destination,
  GalleryPhoto,
  Review,
  User,
} from "./types";
import { DEFAULT_CATEGORIES } from "./categories";
import { haversineKm } from "./geo";
import { MOCK_DESTINATIONS, MOCK_GALLERY, MOCK_REVIEWS } from "./mock-data";

const API_BASE =
  process.env.NEXT_PUBLIC_API_URL || "http://localhost:8080/api/v1";

function getToken(): string | null {
  if (typeof window === "undefined") return null;
  return localStorage.getItem("jy_token");
}

async function apiFetch<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getToken();
  const headers: HeadersInit = {
    "Content-Type": "application/json",
    ...(token ? { Authorization: `Bearer ${token}` } : {}),
    ...(options.headers || {}),
  };

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  if (!res.ok) {
    const errText = await res.text().catch(() => res.statusText);
    throw new Error(errText || `HTTP ${res.status}`);
  }
  return (await res.json()) as T;
}

export async function fetchCategories(): Promise<Category[]> {
  try {
    const data = await apiFetch<{ data?: Category[] } | Category[]>("/categories");
    if (Array.isArray(data)) return data;
    if (data?.data?.length) return data.data;
    return DEFAULT_CATEGORIES;
  } catch {
    return DEFAULT_CATEGORIES;
  }
}

export async function fetchNearbyDestinations(params?: {
  lat?: number;
  lng?: number;
  category?: string;
  q?: string;
  maxDistanceKm?: number;
  minRating?: number;
  isOpenNow?: boolean;
}): Promise<Destination[]> {
  try {
    const qs = new URLSearchParams();
    if (params?.lat) qs.set("lat", String(params.lat));
    if (params?.lng) qs.set("lng", String(params.lng));
    if (params?.q) qs.set("q", params.q);
    if (params?.category && params.category !== "all")
      qs.set("category_slug", params.category);
    if (params?.maxDistanceKm)
      qs.set("max_distance_km", String(params.maxDistanceKm));
    if (params?.minRating) qs.set("min_rating", String(params.minRating));
    if (params?.isOpenNow) qs.set("is_open_now", "true");

    const data = await apiFetch<{
      data?: (Destination & { estimated_minutes?: number })[];
    } | (Destination & { estimated_minutes?: number })[]>(
      `/destinations?${qs.toString()}`
    );
    const rawList = Array.isArray(data) ? data : data?.data ?? [];
    return rawList.map((item) => ({
      ...item,
      travel_minutes: item.travel_minutes ?? item.estimated_minutes,
    }));
  } catch {
    // Fallback to mock data when backend is offline
  }

  const withDynamicDistance = MOCK_DESTINATIONS.map((d) => {
    if (params?.lat !== undefined && params?.lng !== undefined) {
      const dist = haversineKm(params.lat, params.lng, d.latitude, d.longitude);
      return {
        ...d,
        distance_km: Math.round(dist * 100) / 100,
        travel_minutes: Math.max(1, Math.round((dist / 35) * 60)),
      };
    }
    return d;
  });

  return withDynamicDistance.filter((d) => {
    if (params?.category && params.category !== "all" && d.category.slug !== params.category)
      return false;
    if (params?.isOpenNow && !d.is_open) return false;
    if (params?.minRating && d.avg_rating < params.minRating) return false;
    if (
      params?.maxDistanceKm &&
      (d.distance_km ?? 0) > params.maxDistanceKm
    )
      return false;
    if (params?.q) {
      const q = params.q.toLowerCase();
      return (
        d.name.toLowerCase().includes(q) ||
        d.city.toLowerCase().includes(q) ||
        d.category.name.toLowerCase().includes(q) ||
        d.description.toLowerCase().includes(q)
      );
    }
    return true;
  });
}

export async function checkBackendGeofences(
  lat: number,
  lng: number,
  nearbyRadiusMeters = 5000
): Promise<BackendGeofenceCheckSummary | null> {
  try {
    const res = await apiFetch<{ data?: BackendGeofenceCheckSummary }>(
      "/geofences/check",
      {
        method: "POST",
        body: JSON.stringify({
          latitude: lat,
          longitude: lng,
          nearby_radius_meters: nearbyRadiusMeters,
        }),
      }
    );
    return res?.data ?? null;
  } catch {
    return null;
  }
}

export async function reverseGeocodeBackend(
  lat: number,
  lng: number
): Promise<{
  display_name: string;
  city: string;
  address: string;
  latitude: number;
  longitude: number;
} | null> {
  try {
    const res = await apiFetch<{
      data?: {
        geocode?: {
          formatted_address: string;
          city: string;
          subdistrict?: string;
          province?: string;
          latitude: number;
          longitude: number;
        };
      };
    }>(`/geo/reverse?lat=${encodeURIComponent(lat)}&lng=${encodeURIComponent(lng)}`);

    const geo = res?.data?.geocode;
    if (!geo) return null;

    const city = geo.city || geo.province || "Indonesia";
    const address =
      [geo.subdistrict, geo.city, geo.province].filter(Boolean).join(", ") ||
      geo.formatted_address;

    return {
      display_name: geo.formatted_address,
      city,
      address,
      latitude: geo.latitude,
      longitude: geo.longitude,
    };
  } catch {
    return null;
  }
}

export async function fetchTop5Rating(params?: {
  lat?: number;
  lng?: number;
  radiusKm?: number;
  category?: string;
}): Promise<Destination[]> {
  try {
    const qs = new URLSearchParams();
    if (params?.lat !== undefined) qs.set("lat", String(params.lat));
    if (params?.lng !== undefined) qs.set("lng", String(params.lng));
    if (params?.radiusKm) qs.set("radius_km", String(params.radiusKm));
    if (params?.category && params.category !== "all") {
      qs.set("category_slug", params.category);
    }

    const res = await apiFetch<{ data?: Destination[] } | Destination[]>(
      `/destinations/top-rating?${qs.toString()}`
    );
    const list = Array.isArray(res) ? res : res?.data ?? [];
    if (list.length > 0) {
      return list.map((item) => ({
        ...item,
        travel_minutes: item.estimated_minutes ?? item.travel_minutes,
        is_top5: true,
      }));
    }
  } catch {
    // Fallback to mock data below
  }

  return [...MOCK_DESTINATIONS]
    .filter(
      (d) =>
        !params?.category ||
        params.category === "all" ||
        d.category?.slug === params.category
    )
    .sort((a, b) => b.avg_rating - a.avg_rating || b.review_count - a.review_count)
    .slice(0, 5)
    .map((d) => ({ ...d, is_top5: true }));
}

export async function fetchTop10Recommendations(params?: {
  lat?: number;
  lng?: number;
  preferences?: string[];
}): Promise<Destination[]> {
  try {
    const qs = new URLSearchParams();
    if (params?.lat !== undefined) qs.set("lat", String(params.lat));
    if (params?.lng !== undefined) qs.set("lng", String(params.lng));

    const res = await apiFetch<{ data?: Destination[] } | Destination[]>(
      `/destinations/recommendations?${qs.toString()}`
    );
    const list = Array.isArray(res) ? res : res?.data ?? [];
    if (list.length > 0) {
      return list.map((item) => ({
        ...item,
        travel_minutes: item.estimated_minutes ?? item.travel_minutes,
      }));
    }
  } catch {
    // Fallback to composite scoring model matching backend
  }

  const prefSet = new Set(
    (params?.preferences ?? []).map((p) => p.toLowerCase())
  );

  return [...MOCK_DESTINATIONS]
    .map((d) => {
      const dist = d.distance_km ?? 5;
      const proximityScore = 30.0 / (1.0 + dist / 10.0);
      const prefBonus = prefSet.has((d.category?.slug || "").toLowerCase())
        ? 25.0
        : 0.0;
      const matchScore = d.avg_rating * 10.0 + proximityScore + prefBonus;
      return {
        ...d,
        match_score: Number(matchScore.toFixed(1)),
      };
    })
    .sort((a, b) => (b.match_score ?? 0) - (a.match_score ?? 0))
    .slice(0, 10);
}

export async function fetchDestinationById(id: number): Promise<{
  destination: Destination | null;
  gallery: GalleryPhoto[];
  reviews: Review[];
}> {
  try {
    const res = await apiFetch<{
      data?:
        | (Destination & { reviews?: Review[]; gallery?: GalleryPhoto[] })
        | {
            destination: Destination;
            distance_km?: number;
            estimated_minutes?: number;
            reviews?: Review[];
            gallery?: GalleryPhoto[];
          };
    }>(`/destinations/${id}`);

    const payload = res?.data;
    if (payload) {
      if ("destination" in payload && payload.destination) {
        const dest: Destination = {
          ...payload.destination,
          distance_km: payload.distance_km ?? payload.destination.distance_km,
          travel_minutes:
            payload.estimated_minutes ?? payload.destination.travel_minutes,
        };
        const gallery =
          payload.gallery ??
          (await apiFetch<{ data?: GalleryPhoto[] }>(
            `/destinations/${id}/gallery`
          )
            .then((g) => g?.data ?? [])
            .catch(() => []));
        return {
          destination: dest,
          gallery,
          reviews: payload.reviews ?? [],
        };
      }

      const flatDest = payload as Destination & {
        reviews?: Review[];
        gallery?: GalleryPhoto[];
      };
      const galleryRes = await apiFetch<{ data?: GalleryPhoto[] }>(
        `/destinations/${id}/gallery`
      ).catch(() => ({ data: [] }));
      return {
        destination: flatDest,
        gallery: flatDest.gallery ?? galleryRes?.data ?? [],
        reviews: flatDest.reviews ?? [],
      };
    }
  } catch {
    // Fallback to mock
  }

  const found = MOCK_DESTINATIONS.find((d) => d.id === id) ?? null;
  return {
    destination: found,
    gallery: MOCK_GALLERY.filter((g) => g.destination_id === id || id === 1),
    reviews: MOCK_REVIEWS.filter((r) => r.destination_id === id || id === 1),
  };
}

export async function loginRequest(email: string, password: string): Promise<{
  token: string;
  user: User;
}> {
  return apiFetch<{ token: string; user: User }>("/auth/login", {
    method: "POST",
    body: JSON.stringify({ email, password }),
  });
}

export async function registerRequest(
  name: string,
  email: string,
  password: string
): Promise<{ token: string; user: User }> {
  return apiFetch<{ token: string; user: User }>("/auth/register", {
    method: "POST",
    body: JSON.stringify({ name, email, password }),
  });
}
