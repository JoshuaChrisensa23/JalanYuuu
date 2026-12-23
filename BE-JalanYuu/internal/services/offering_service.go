package services

import (
	"fmt"
	"strings"

	"jalanyuu-be/internal/models"
)

// OfferingSchema describes category-specific offering templates for clients/FE.
type OfferingSchema struct {
	CategorySlug       string   `json:"category_slug"`
	DefaultOffering    string   `json:"default_offering_type"`
	AllowedOfferings   []string `json:"allowed_offering_types"`
	Title              string   `json:"title"`
	DefaultPriceUnit   string   `json:"default_price_unit"`
	SuggestedGroups    []string `json:"suggested_category_groups"`
	SuggestedAttrsKeys []string `json:"suggested_attribute_keys"`
}

var validOfferingTypes = map[string]bool{
	models.OfferingMenuItem:   true,
	models.OfferingRoomTier:   true,
	models.OfferingTicketTier: true,
	models.OfferingPackage:    true,
	models.OfferingFacility:   true,
}

// IsValidOfferingType checks whether an offering_type is supported.
func IsValidOfferingType(t string) bool {
	return validOfferingTypes[strings.ToLower(strings.TrimSpace(t))]
}

// ResolveOfferingType infers the default offering_type from category slug when omitted,
// or validates an explicitly provided offering_type.
func ResolveOfferingType(categorySlug, requestedType string) (string, error) {
	req := strings.ToLower(strings.TrimSpace(requestedType))
	if req != "" {
		if !validOfferingTypes[req] {
			return "", fmt.Errorf("invalid offering_type %q: must be one of menu_item, room_tier, ticket_tier, package, facility", requestedType)
		}
		return req, nil
	}

	slug := strings.ToLower(strings.TrimSpace(categorySlug))
	switch slug {
	case "restoran", "cafe", "kuliner":
		return models.OfferingMenuItem, nil
	case "hotel", "penginapan", "resort", "vila":
		return models.OfferingRoomTier, nil
	default:
		return models.OfferingTicketTier, nil
	}
}

// DefaultPriceUnit returns a sensible Indonesian unit for an offering type.
func DefaultPriceUnit(offeringType string) string {
	switch offeringType {
	case models.OfferingMenuItem:
		return "porsi"
	case models.OfferingRoomTier:
		return "malam"
	case models.OfferingTicketTier:
		return "orang"
	case models.OfferingPackage:
		return "paket"
	case models.OfferingFacility:
		return "jam"
	default:
		return "IDR"
	}
}

// GetOfferingSchema returns category-aware guidance for menus, room tiers, or ticket tiers.
func GetOfferingSchema(categorySlug string) OfferingSchema {
	slug := strings.ToLower(strings.TrimSpace(categorySlug))
	switch slug {
	case "restoran", "cafe", "kuliner":
		return OfferingSchema{
			CategorySlug:       slug,
			DefaultOffering:    models.OfferingMenuItem,
			AllowedOfferings:   []string{models.OfferingMenuItem, models.OfferingPackage},
			Title:              "Menu Makanan & Minuman",
			DefaultPriceUnit:   "porsi",
			SuggestedGroups:    []string{"Makanan Utama", "Minuman", "Camilan / Dessert", "Paket Hemat"},
			SuggestedAttrsKeys: []string{"is_halal", "is_vegetarian", "spicy_level", "portion_size"},
		}
	case "hotel", "penginapan", "resort", "vila":
		return OfferingSchema{
			CategorySlug:       slug,
			DefaultOffering:    models.OfferingRoomTier,
			AllowedOfferings:   []string{models.OfferingRoomTier, models.OfferingPackage, models.OfferingFacility},
			Title:              "Level & Tipe Kamar",
			DefaultPriceUnit:   "malam",
			SuggestedGroups:    []string{"Standard", "Superior", "Deluxe", "Suite", "Family Room"},
			SuggestedAttrsKeys: []string{"bed_type", "max_guests", "room_size_sqm", "breakfast_included", "amenities"},
		}
	default:
		return OfferingSchema{
			CategorySlug:       slug,
			DefaultOffering:    models.OfferingTicketTier,
			AllowedOfferings:   []string{models.OfferingTicketTier, models.OfferingPackage, models.OfferingFacility},
			Title:              "Level Tiket & Wahana",
			DefaultPriceUnit:   "orang",
			SuggestedGroups:    []string{"Tiket Reguler", "Tiket VIP", "Fast Track", "Paket Terusan", "Sewa Fasilitas"},
			SuggestedAttrsKeys: []string{"age_group", "day_type", "includes", "quota_per_day"},
		}
	}
}
