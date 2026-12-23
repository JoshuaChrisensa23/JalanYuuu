package ingestor

import (
	"path/filepath"
	"testing"
)

func TestLoadCuratedJSON_AllCategoriesAndValidIndonesiaCoords(t *testing.T) {
	datasetPath := filepath.Join("..", "..", "data", "indonesia_places.json")
	places, err := LoadCuratedJSON(datasetPath)
	if err != nil {
		t.Fatalf("expected curated dataset to load: %v", err)
	}
	if len(places) < 35 {
		t.Fatalf("expected at least 35 curated places, got %d", len(places))
	}

	requiredCategories := map[string]bool{
		"alam":      false,
		"cafe":      false,
		"hotel":     false,
		"restoran":  false,
		"kuliner":   false,
		"budaya":    false,
		"keluarga":  false,
		"spot-foto": false,
	}

	for _, p := range places {
		if p.Name == "" || p.City == "" || p.Address == "" {
			t.Fatalf("place missing required fields: %+v", p)
		}
		if p.Latitude < -11.5 || p.Latitude > 6.5 {
			t.Fatalf("place %q latitude %f outside Indonesia bounds", p.Name, p.Latitude)
		}
		if p.Longitude < 94.5 || p.Longitude > 141.5 {
			t.Fatalf("place %q longitude %f outside Indonesia bounds", p.Name, p.Longitude)
		}
		if len(p.Photos) == 0 {
			t.Fatalf("place %q must have at least 1 photo", p.Name)
		}
		if _, ok := requiredCategories[p.CategorySlug]; ok {
			requiredCategories[p.CategorySlug] = true
		}
	}

	for slug, found := range requiredCategories {
		if !found {
			t.Fatalf("curated dataset missing category %q", slug)
		}
	}
}

func TestMapOSMToCategory(t *testing.T) {
	cases := []struct {
		tags     map[string]string
		wantSlug string
	}{
		{map[string]string{"amenity": "cafe"}, "cafe"},
		{map[string]string{"amenity": "restaurant"}, "restoran"},
		{map[string]string{"tourism": "hotel"}, "hotel"},
		{map[string]string{"tourism": "museum"}, "budaya"},
		{map[string]string{"tourism": "theme_park"}, "keluarga"},
		{map[string]string{"tourism": "viewpoint"}, "spot-foto"},
		{map[string]string{"natural": "peak"}, "alam"},
	}

	for _, tc := range cases {
		got, _ := MapOSMToCategory(tc.tags)
		if got != tc.wantSlug {
			t.Fatalf("MapOSMToCategory(%v) = %q, want %q", tc.tags, got, tc.wantSlug)
		}
	}
}

func TestMapGoogleTypeToCategory(t *testing.T) {
	cases := []struct {
		primary  string
		types    []string
		fallback string
		want     string
	}{
		{"coffee_shop", []string{"cafe"}, "alam", "cafe"},
		{"resort_hotel", []string{"lodging"}, "alam", "hotel"},
		{"indonesian_restaurant", []string{"restaurant"}, "alam", "restoran"},
		{"hindu_temple", []string{"tourist_attraction"}, "alam", "budaya"},
		{"zoo", []string{"tourist_attraction"}, "alam", "keluarga"},
		{"national_park", []string{"park"}, "spot-foto", "alam"},
	}

	for _, tc := range cases {
		got := MapGoogleTypeToCategory(tc.primary, tc.types, tc.fallback)
		if got != tc.want {
			t.Fatalf("MapGoogleTypeToCategory(%q) = %q, want %q", tc.primary, got, tc.want)
		}
	}
}

func TestDeduplicatePlaces(t *testing.T) {
	input := []PlaceInput{
		{Name: "Kawah Putih Ciwidey", City: "Bandung", Source: "curated_web"},
		{Name: "kawah putih ciwidey", City: "bandung", Source: "openstreetmap_overpass"},
		{Name: "Filosofi Kopi Melawai", City: "Jakarta Selatan", Source: "curated_web"},
	}

	got := DeduplicatePlaces(input)
	if len(got) != 2 {
		t.Fatalf("expected 2 deduplicated places, got %d", len(got))
	}
	if got[0].Source != "curated_web" {
		t.Fatalf("expected first source curated_web to win, got %q", got[0].Source)
	}
}

func TestExtractCityProvinceFromGoogle(t *testing.T) {
	cases := []struct {
		name         string
		components   []googleAddressComponent
		wantCity     string
		wantProvince string
	}{
		{
			name: "Kota Bandung",
			components: []googleAddressComponent{
				{LongText: "Kota Bandung", Types: []string{"administrative_area_level_2", "political"}},
				{LongText: "Jawa Barat", Types: []string{"administrative_area_level_1", "political"}},
			},
			wantCity:     "Bandung",
			wantProvince: "Jawa Barat",
		},
		{
			name: "Kabupaten Bogor",
			components: []googleAddressComponent{
				{LongText: "Kabupaten Bogor", Types: []string{"administrative_area_level_2", "political"}},
				{LongText: "Jawa Barat", Types: []string{"administrative_area_level_1", "political"}},
			},
			wantCity:     "Bogor",
			wantProvince: "Jawa Barat",
		},
		{
			name: "Jakarta Utara",
			components: []googleAddressComponent{
				{LongText: "Kota Jakarta Utara", Types: []string{"administrative_area_level_2", "political"}},
				{LongText: "Daerah Khusus Ibukota Jakarta", Types: []string{"administrative_area_level_1", "political"}},
			},
			wantCity:     "Jakarta Utara",
			wantProvince: "DKI Jakarta",
		},
		{
			name:         "Fallback when empty",
			components:   nil,
			wantCity:     "FallbackCity",
			wantProvince: "FallbackProvince",
		},
	}

	for _, tc := range cases {
		city, prov := ExtractCityProvinceFromGoogle(tc.components, "FallbackCity", "FallbackProvince")
		if city != tc.wantCity || prov != tc.wantProvince {
			t.Fatalf("%s: got (%q, %q), want (%q, %q)", tc.name, city, prov, tc.wantCity, tc.wantProvince)
		}
	}
}

func TestMapKaggleCategoryToSlug(t *testing.T) {
	cases := map[string]string{
		"Bahari":             "alam",
		"Cagar Alam":         "alam",
		"Budaya":             "budaya",
		"Tempat Ibadah":      "budaya",
		"Taman Hiburan":      "keluarga",
		"Pusat Perbelanjaan": "kuliner",
		"Lainnya":            "spot-foto",
	}
	for raw, want := range cases {
		if got := MapKaggleCategoryToSlug(raw); got != want {
			t.Fatalf("MapKaggleCategoryToSlug(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestFormatRupiah(t *testing.T) {
	if got := FormatRupiah(0); got != "Gratis" {
		t.Fatalf("FormatRupiah(0) = %q, want Gratis", got)
	}
	if got := FormatRupiah(25000); got != "Rp 25.000" {
		t.Fatalf("FormatRupiah(25000) = %q, want Rp 25.000", got)
	}
	if got := FormatRupiah(1500000); got != "Rp 1.500.000" {
		t.Fatalf("FormatRupiah(1500000) = %q, want Rp 1.500.000", got)
	}
}

func TestLoadKaggleTourismCSV(t *testing.T) {
	csvPath := filepath.Join("..", "..", "data", "kaggle_indonesia_tourism.csv")
	places, err := LoadKaggleTourismCSV(csvPath)
	if err != nil {
		t.Fatalf("expected kaggle csv to load: %v", err)
	}
	if len(places) < 400 {
		t.Fatalf("expected at least 400 kaggle places, got %d", len(places))
	}
	for _, p := range places {
		if p.Name == "" || p.City == "" {
			t.Fatalf("kaggle place missing name/city: %+v", p)
		}
		if p.Latitude < -11.5 || p.Latitude > 6.5 || p.Longitude < 94.5 || p.Longitude > 141.5 {
			t.Fatalf("kaggle place %q outside Indonesia bounds: (%f, %f)", p.Name, p.Latitude, p.Longitude)
		}
	}
}
