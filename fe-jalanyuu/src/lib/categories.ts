import type { ComponentType } from "react";
import {
  IconBed,
  IconBuildingBank,
  IconCamera,
  IconChefHat,
  IconCoffee,
  IconMapPin,
  IconToolsKitchen2,
  IconTrees,
  IconUsersGroup,
} from "@tabler/icons-react";
import type { Category, CategorySlug } from "./types";

export interface CategoryVisual {
  slug: CategorySlug;
  name: string;
  color: string;
  iconKey: string;
  Icon: ComponentType<{ size?: number; stroke?: number; className?: string }>;
  description: string;
}

export const CATEGORY_VISUALS: Record<string, CategoryVisual> = {
  alam: {
    slug: "alam",
    name: "Alam",
    color: "#10B981",
    iconKey: "pin-nature",
    Icon: IconTrees,
    description: "Pegunungan, pantai, air terjun, dan taman nasional",
  },
  kuliner: {
    slug: "kuliner",
    name: "Kuliner",
    color: "#F59E0B",
    iconKey: "pin-food",
    Icon: IconToolsKitchen2,
    description: "Restoran, kafe, dan pusat kuliner khas daerah",
  },
  budaya: {
    slug: "budaya",
    name: "Budaya",
    color: "#8B5CF6",
    iconKey: "pin-culture",
    Icon: IconBuildingBank,
    description: "Museum, situs sejarah, candi, dan kampung adat",
  },
  keluarga: {
    slug: "keluarga",
    name: "Keluarga",
    color: "#0EA5E9",
    iconKey: "pin-family",
    Icon: IconUsersGroup,
    description: "Taman bermain, kebun binatang, dan wisata ramah keluarga",
  },
  "spot-foto": {
    slug: "spot-foto",
    name: "Spot Foto",
    color: "#EC4899",
    iconKey: "pin-camera",
    Icon: IconCamera,
    description: "Lokasi estetik, gardu pandang, dan pemandangan ikonik",
  },
  cafe: {
    slug: "cafe",
    name: "Cafe",
    color: "#B45309",
    iconKey: "pin-cafe",
    Icon: IconCoffee,
    description: "Kedai kopi, coffee shop estetik, dan tempat nongkrong",
  },
  hotel: {
    slug: "hotel",
    name: "Hotel",
    color: "#2563EB",
    iconKey: "pin-hotel",
    Icon: IconBed,
    description: "Hotel, resort, vila, dan penginapan wisata",
  },
  restoran: {
    slug: "restoran",
    name: "Restoran",
    color: "#DC2626",
    iconKey: "pin-restaurant",
    Icon: IconChefHat,
    description: "Restoran keluarga, fine dining, dan rumah makan legendaris",
  },
};

export const DEFAULT_CATEGORIES: Category[] = Object.values(CATEGORY_VISUALS).map(
  (v, index) => ({
    id: index + 1,
    name: v.name,
    slug: v.slug,
    icon_key: v.iconKey,
    description: v.description,
    color: v.color,
  })
);

export function getCategoryVisual(slug?: string): CategoryVisual {
  if (slug && CATEGORY_VISUALS[slug]) {
    return CATEGORY_VISUALS[slug];
  }
  return {
    slug: slug || "lainnya",
    name: "Lainnya",
    color: "#6366F1",
    iconKey: "pin-default",
    Icon: IconMapPin,
    description: "Destinasi wisata pilihan",
  };
}
