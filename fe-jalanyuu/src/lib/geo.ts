export interface GeocodeResult {
  display_name: string;
  city: string;
  address: string;
  latitude: number;
  longitude: number;
}

export interface GeofenceCheckResult {
  destinationId: number;
  destinationName: string;
  inside: boolean;
  distanceMeters: number;
  radiusMeters: number;
}

export const DEFAULT_GEOFENCE_RADIUS_M = 500;

export function haversineKm(
  lat1: number,
  lng1: number,
  lat2: number,
  lng2: number
): number {
  const R = 6371;
  const dLat = ((lat2 - lat1) * Math.PI) / 180;
  const dLng = ((lng2 - lng1) * Math.PI) / 180;
  const a =
    Math.sin(dLat / 2) * Math.sin(dLat / 2) +
    Math.cos((lat1 * Math.PI) / 180) *
      Math.cos((lat2 * Math.PI) / 180) *
      Math.sin(dLng / 2) *
      Math.sin(dLng / 2);
  return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(1 - a));
}

export function haversineMeters(
  lat1: number,
  lng1: number,
  lat2: number,
  lng2: number
): number {
  return Math.round(haversineKm(lat1, lng1, lat2, lng2) * 1000);
}

export function checkGeofence(
  userLat: number,
  userLng: number,
  target: { id: number; name: string; latitude: number; longitude: number },
  radiusMeters = DEFAULT_GEOFENCE_RADIUS_M
): GeofenceCheckResult {
  const distanceMeters = haversineMeters(
    userLat,
    userLng,
    target.latitude,
    target.longitude
  );
  return {
    destinationId: target.id,
    destinationName: target.name,
    inside: distanceMeters <= radiusMeters,
    distanceMeters,
    radiusMeters,
  };
}

export interface GeofenceFeatureCollection {
  type: "FeatureCollection";
  features: Array<{
    type: "Feature";
    properties: { radiusMeters: number };
    geometry: {
      type: "Polygon";
      coordinates: [Array<[number, number]>];
    };
  }>;
}

/**
 * Generates a GeoJSON Polygon approximating a circle for MapLibre geofence rendering.
 */
export function createGeofenceCircleGeoJSON(
  lng: number,
  lat: number,
  radiusMeters = DEFAULT_GEOFENCE_RADIUS_M,
  points = 48
): GeofenceFeatureCollection {
  const coords: [number, number][] = [];
  const distanceX =
    radiusMeters / (111320 * Math.cos((lat * Math.PI) / 180));
  const distanceY = radiusMeters / 110574;

  for (let i = 0; i < points; i++) {
    const theta = (i / points) * (2 * Math.PI);
    const x = distanceX * Math.cos(theta);
    const y = distanceY * Math.sin(theta);
    coords.push([lng + x, lat + y]);
  }
  coords.push(coords[0]);

  return {
    type: "FeatureCollection",
    features: [
      {
        type: "Feature",
        properties: { radiusMeters },
        geometry: {
          type: "Polygon",
          coordinates: [coords],
        },
      },
    ],
  };
}

const FALLBACK_GEOCODE: Record<string, GeocodeResult> = {
  bandung: {
    display_name: "Kota Bandung, Jawa Barat, Indonesia",
    city: "Bandung",
    address: "Pusat Kota Bandung, Jawa Barat",
    latitude: -6.9175,
    longitude: 107.6191,
  },
  ciwidey: {
    display_name: "Ciwidey, Kabupaten Bandung, Jawa Barat",
    city: "Bandung",
    address: "Kecamatan Ciwidey, Kab. Bandung",
    latitude: -7.0942,
    longitude: 107.4489,
  },
  lembang: {
    display_name: "Lembang, Kabupaten Bandung Barat, Jawa Barat",
    city: "Bandung",
    address: "Kecamatan Lembang, Bandung Barat",
    latitude: -6.8117,
    longitude: 107.6175,
  },
  yogyakarta: {
    display_name: "Kota Yogyakarta, Daerah Istimewa Yogyakarta",
    city: "Yogyakarta",
    address: "Pusat Kota Yogyakarta",
    latitude: -7.7956,
    longitude: 110.3695,
  },
  bali: {
    display_name: "Denpasar, Bali, Indonesia",
    city: "Bali",
    address: "Bali, Indonesia",
    latitude: -8.4095,
    longitude: 115.1889,
  },
  jakarta: {
    display_name: "DKI Jakarta, Indonesia",
    city: "Jakarta",
    address: "Jakarta Pusat, DKI Jakarta",
    latitude: -6.2088,
    longitude: 106.8456,
  },
};

export async function geocodeAddress(query: string): Promise<GeocodeResult[]> {
  const clean = query.trim();
  if (!clean) return [];

  try {
    const url = `https://nominatim.openstreetmap.org/search?format=json&addressdetails=1&limit=5&countrycodes=id&q=${encodeURIComponent(
      clean
    )}`;
    const res = await fetch(url, {
      headers: { Accept: "application/json" },
      signal: AbortSignal.timeout(4000),
    });
    if (res.ok) {
      const items = (await res.json()) as Array<{
        display_name: string;
        lat: string;
        lon: string;
        address?: { city?: string; town?: string; county?: string; state?: string };
      }>;
      if (items.length > 0) {
        return items.map((item) => ({
          display_name: item.display_name,
          city:
            item.address?.city ||
            item.address?.town ||
            item.address?.county ||
            item.address?.state ||
            "Indonesia",
          address: item.display_name,
          latitude: Number(item.lat),
          longitude: Number(item.lon),
        }));
      }
    }
  } catch {
    // Fallback below
  }

  const lower = clean.toLowerCase();
  return Object.entries(FALLBACK_GEOCODE)
    .filter(([key]) => key.includes(lower) || lower.includes(key))
    .map(([, val]) => val);
}

export async function reverseGeocode(
  lat: number,
  lng: number
): Promise<GeocodeResult> {
  try {
    const url = `https://nominatim.openstreetmap.org/reverse?format=json&lat=${lat}&lon=${lng}`;
    const res = await fetch(url, {
      headers: { Accept: "application/json" },
      signal: AbortSignal.timeout(4000),
    });
    if (res.ok) {
      const data = (await res.json()) as {
        display_name?: string;
        address?: {
          road?: string;
          suburb?: string;
          city?: string;
          town?: string;
          county?: string;
          state?: string;
        };
      };
      const city =
        data.address?.city ||
        data.address?.town ||
        data.address?.county ||
        data.address?.state ||
        "Bandung";
      return {
        display_name: data.display_name || `${lat.toFixed(4)}, ${lng.toFixed(4)}`,
        city,
        address:
          [data.address?.road, data.address?.suburb, city]
            .filter(Boolean)
            .join(", ") || `${lat.toFixed(4)}, ${lng.toFixed(4)}`,
        latitude: lat,
        longitude: lng,
      };
    }
  } catch {
    // Fallback below
  }

  return {
    display_name: `Koordinat ${lat.toFixed(4)}, ${lng.toFixed(4)}`,
    city: "Bandung",
    address: `Area ${lat.toFixed(4)}, ${lng.toFixed(4)}`,
    latitude: lat,
    longitude: lng,
  };
}
