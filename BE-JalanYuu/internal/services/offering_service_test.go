package services

import (
	"testing"

	"jalanyuu-be/internal/models"
)

func TestResolveOfferingType(t *testing.T) {
	tests := []struct {
		name     string
		slug     string
		reqType  string
		wantType string
		wantErr  bool
	}{
		{"restoran defaults to menu_item", "restoran", "", models.OfferingMenuItem, false},
		{"cafe defaults to menu_item", "cafe", "", models.OfferingMenuItem, false},
		{"kuliner defaults to menu_item", "kuliner", "", models.OfferingMenuItem, false},
		{"hotel defaults to room_tier", "hotel", "", models.OfferingRoomTier, false},
		{"alam defaults to ticket_tier", "alam", "", models.OfferingTicketTier, false},
		{"keluarga defaults to ticket_tier", "keluarga", "", models.OfferingTicketTier, false},
		{"explicit package allowed", "hotel", "package", models.OfferingPackage, false},
		{"invalid offering type rejected", "restoran", "invalid_type", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveOfferingType(tc.slug, tc.reqType)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err = %v, wantErr = %v", err, tc.wantErr)
			}
			if got != tc.wantType {
				t.Fatalf("got %q, want %q", got, tc.wantType)
			}
		})
	}
}

func TestGetOfferingSchema(t *testing.T) {
	if s := GetOfferingSchema("restoran"); s.DefaultOffering != models.OfferingMenuItem || s.DefaultPriceUnit != "porsi" {
		t.Fatalf("unexpected restoran schema: %+v", s)
	}
	if s := GetOfferingSchema("hotel"); s.DefaultOffering != models.OfferingRoomTier || s.DefaultPriceUnit != "malam" {
		t.Fatalf("unexpected hotel schema: %+v", s)
	}
	if s := GetOfferingSchema("keluarga"); s.DefaultOffering != models.OfferingTicketTier || s.DefaultPriceUnit != "orang" {
		t.Fatalf("unexpected keluarga schema: %+v", s)
	}
}
