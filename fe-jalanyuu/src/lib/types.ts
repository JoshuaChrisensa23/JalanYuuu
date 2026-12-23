export type Role = "guest" | "user" | "owner" | "admin";

export type LevelNumber = 1 | 2 | 3 | 4 | 5;

export type LevelName = "NewBee" | "Looker" | "Reviewer" | "Guider" | "Traveler";

export interface User {
  id: number;
  name: string;
  email: string;
  role: Exclude<Role, "guest">;
  level: LevelNumber;
  level_name: LevelName;
  preferences?: string;
  saved_count?: number;
  review_count?: number;
  trips_15km_count?: number;
  trips_40km_count?: number;
  created_at?: string;
}

export type CategorySlug = "alam" | "kuliner" | "budaya" | "keluarga" | "spot-foto" | string;

export interface Category {
  id: number;
  name: string;
  slug: CategorySlug;
  icon_key: string;
  icon_url?: string;
  description: string;
  color?: string;
}

export interface Destination {
  id: number;
  owner_id?: number | null;
  category_id: number;
  category: Category;
  name: string;
  description: string;
  address: string;
  city: string;
  latitude: number;
  longitude: number;
  ticket_price: string;
  operational_hours: string;
  is_open: boolean;
  current_condition: string;
  condition_updated_at?: string;
  avg_rating: number;
  review_count: number;
  status: "approved" | "pending" | "rejected";
  distance_km?: number;
  travel_minutes?: number;
  estimated_minutes?: number;
  match_score?: number;
  match_reasons?: string[];
  is_top5?: boolean;
  cover_url?: string;
}

export interface GalleryPhoto {
  id: string;
  destination_id: number;
  url: string;
  caption: string;
  uploader_name: string;
  uploader_level: LevelName;
  is_official_owner: boolean;
  priority_score: number;
  created_at: string;
}

export interface Review {
  id: number;
  user_id: number;
  user: Pick<User, "id" | "name" | "level" | "level_name">;
  destination_id: number;
  rating: number;
  comment: string;
  owner_reply?: string;
  owner_replied_at?: string;
  created_at: string;
}

export interface SavedDestination {
  id: number;
  destination_id: number;
  destination: Destination;
  folder_name: string;
  created_at: string;
}

export interface Trip {
  id: number;
  destination_id: number;
  destination_name: string;
  category_slug: CategorySlug;
  start_lat: number;
  start_lng: number;
  distance_km: number;
  status: "ongoing" | "completed";
  started_at: string;
  completed_at?: string;
}

export interface OwnerClaim {
  id: number;
  user_id: number;
  user_name: string;
  destination_id?: number | null;
  destination_name: string;
  document_url: string;
  notes: string;
  status: "pending" | "approved" | "rejected";
  admin_note?: string;
  created_at: string;
}

export interface ReportItem {
  id: number;
  target_type: "review" | "photo";
  target_id: string;
  reason: string;
  reporter_name: string;
  status: "pending" | "resolved" | "dismissed";
  created_at: string;
}

export interface GeoPoint {
  lat: number;
  lng: number;
}

export interface BackendGeofence {
  id: number;
  destination_id?: number | null;
  destination?: Destination | null;
  name: string;
  fence_type: "circle" | "polygon";
  zone_category: string;
  center_lat: number;
  center_lng: number;
  radius_meters: number;
  polygon_coords?: GeoPoint[];
  is_active: boolean;
  notify_on_enter: boolean;
  notify_message?: string;
}

export interface BackendGeofenceCheckItem {
  geofence: BackendGeofence;
  is_inside: boolean;
  distance_meters: number;
}

export interface BackendGeofenceCheckSummary {
  latitude: number;
  longitude: number;
  inside_geofences: BackendGeofenceCheckItem[];
  nearby_geofences: BackendGeofenceCheckItem[];
  events_recorded: number;
}
