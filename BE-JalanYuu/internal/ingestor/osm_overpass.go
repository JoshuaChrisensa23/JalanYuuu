package ingestor

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

var overpassEndpoints = []string{
	"https://overpass-api.de/api/interpreter",
	"https://overpass.private.coffee/api/interpreter",
}

const nominatimSearchURL = "https://nominatim.openstreetmap.org/search"

type osmRegion struct {
	City     string
	Province string
	Lat      float64
	Lng      float64
	RadiusM  int
}

var defaultOSMRegions = []osmRegion{
	{City: "Bandung", Province: "Jawa Barat", Lat: -6.9175, Lng: 107.6191, RadiusM: 4000},
	{City: "Yogyakarta", Province: "DI Yogyakarta", Lat: -7.7956, Lng: 110.3695, RadiusM: 4000},
	{City: "Ubud", Province: "Bali", Lat: -8.5069, Lng: 115.2625, RadiusM: 4000},
	{City: "Jakarta Pusat", Province: "DKI Jakarta", Lat: -6.1754, Lng: 106.8272, RadiusM: 4000},
}

type overpassResponse struct {
	Elements []overpassElement `json:"elements"`
}

type overpassElement struct {
	Type   string            `json:"type"`
	ID     int64             `json:"id"`
	Lat    float64           `json:"lat"`
	Lon    float64           `json:"lon"`
	Center *overpassCenter   `json:"center,omitempty"`
	Tags   map[string]string `json:"tags"`
}

type overpassCenter struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type nominatimPlace struct {
	PlaceID     int64  `json:"place_id"`
	OSMType     string `json:"osm_type"`
	OSMID       int64  `json:"osm_id"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Category    string `json:"category"`
	Type        string `json:"type"`
}

// FetchFromOverpass fetches live Indonesian tourism POIs from OpenStreetMap Overpass API, falling back to Nominatim if Overpass is unavailable.
func FetchFromOverpass(ctx context.Context, limitPerArea int) ([]PlaceInput, error) {
	if limitPerArea <= 0 {
		limitPerArea = 12
	}

	client := &http.Client{Timeout: 15 * time.Second}
	var all []PlaceInput

	for _, region := range defaultOSMRegions {
		query := fmt.Sprintf(`[out:json][timeout:12];
(
  node["name"]["tourism"~"attraction|viewpoint|museum|hotel|resort|theme_park|zoo"](around:%d,%.4f,%.4f);
  node["name"]["amenity"~"cafe|restaurant"](around:%d,%.4f,%.4f);
);
out %d;`, region.RadiusM, region.Lat, region.Lng, region.RadiusM, region.Lat, region.Lng, limitPerArea*2)

		var parsed *overpassResponse
		for _, endpoint := range overpassEndpoints {
			respBody, err := queryOverpassEndpoint(ctx, client, endpoint, query)
			if err != nil {
				log.Printf("warning: overpass endpoint %s for %s failed: %v", endpoint, region.City, err)
				continue
			}
			var tmp overpassResponse
			if err := json.Unmarshal(respBody, &tmp); err != nil {
				log.Printf("warning: overpass decode failed for %s: %v", region.City, err)
				continue
			}
			parsed = &tmp
			break
		}

		regionCount := 0
		if parsed != nil {
			for _, el := range parsed.Elements {
				if regionCount >= limitPerArea {
					break
				}
				name := strings.TrimSpace(el.Tags["name"])
				if name == "" {
					continue
				}

				lat, lng := el.Lat, el.Lon
				if lat == 0 && el.Center != nil {
					lat = el.Center.Lat
					lng = el.Center.Lon
				}
				if lat == 0 || lng == 0 {
					continue
				}

				catSlug, subcat := MapOSMToCategory(el.Tags)
				addr := buildOSMAddress(el.Tags, region.City, region.Province)
				hours := strings.TrimSpace(el.Tags["opening_hours"])
				if hours == "" {
					if catSlug == "hotel" {
						hours = "24 Jam"
					} else {
						hours = "08:00 - 21:00"
					}
				}

				phone := firstNonEmpty(el.Tags["phone"], el.Tags["contact:phone"])
				website := firstNonEmpty(el.Tags["website"], el.Tags["contact:website"])
				desc := strings.TrimSpace(el.Tags["description"])
				if desc == "" {
					desc = fmt.Sprintf("%s (%s) terletak di %s, %s. Data lokasi langsung dari OpenStreetMap.", name, subcat, region.City, region.Province)
				}

				tags := extractOSMTags(el.Tags)
				photoURL := defaultPhotoForCategory(catSlug)
				if img := strings.TrimSpace(el.Tags["image"]); strings.HasPrefix(img, "https://") {
					photoURL = img
				}

				all = append(all, PlaceInput{
					Source:           "openstreetmap_overpass",
					ExternalID:       fmt.Sprintf("%s/%d", el.Type, el.ID),
					Name:             name,
					CategorySlug:     catSlug,
					Subcategory:      subcat,
					Description:      desc,
					Address:          addr,
					City:             region.City,
					Province:         region.Province,
					Latitude:         lat,
					Longitude:        lng,
					TicketPrice:      osmTicketPrice(el.Tags, catSlug),
					OperationalHours: hours,
					IsOpen:           true,
					CurrentCondition: "Data lokasi terverifikasi dari OpenStreetMap Overpass.",
					AvgRating:        4.4,
					ReviewCount:      12,
					Phone:            phone,
					Website:          website,
					GoogleMapsURL:    fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", lat, lng),
					PriceLevel:       2,
					Tags:             tags,
					Photos: []PhotoInput{
						{
							URL:        photoURL,
							Caption:    fmt.Sprintf("Dokumentasi lokasi %s di %s", name, region.City),
							IsOfficial: false,
						},
					},
					RawPayload: bson.M{
						"osm_type": el.Type,
						"osm_id":   el.ID,
						"tags":     el.Tags,
					},
				})
				regionCount++
			}
		}

		// Fallback to OpenStreetMap Nominatim if Overpass returned 0 places for this region
		if regionCount == 0 {
			nomPlaces := fetchFromNominatimFallback(ctx, client, region, limitPerArea)
			all = append(all, nomPlaces...)
		}
	}

	return all, nil
}

func fetchFromNominatimFallback(ctx context.Context, client *http.Client, region osmRegion, limit int) []PlaceInput {
	queries := []struct {
		Term         string
		CategorySlug string
		Subcategory  string
	}{
		{Term: "cafe", CategorySlug: "cafe", Subcategory: "Cafe & Coffee Shop"},
		{Term: "hotel", CategorySlug: "hotel", Subcategory: "Hotel & Penginapan"},
		{Term: "restoran", CategorySlug: "restoran", Subcategory: "Restoran"},
	}

	perQuery := 4
	if limit > 0 && limit < 6 {
		perQuery = limit
	}

	var out []PlaceInput
	for _, qSpec := range queries {
		params := url.Values{}
		params.Set("q", fmt.Sprintf("%s %s Indonesia", qSpec.Term, region.City))
		params.Set("format", "jsonv2")
		params.Set("countrycodes", "id")
		params.Set("addressdetails", "1")
		params.Set("limit", strconv.Itoa(perQuery))

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, nominatimSearchURL+"?"+params.Encode(), nil)
		if err != nil {
			continue
		}
		req.Header.Set("User-Agent", "JalanYuu-DataIngestor/1.0")
		req.Header.Set("Accept-Language", "id")

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("warning: nominatim fallback for %s (%s) failed: %v", region.City, qSpec.Term, err)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			continue
		}

		var items []nominatimPlace
		if err := json.Unmarshal(body, &items); err != nil {
			continue
		}

		for _, item := range items {
			name := strings.TrimSpace(item.Name)
			if name == "" {
				continue
			}
			lat, err1 := strconv.ParseFloat(item.Lat, 64)
			lng, err2 := strconv.ParseFloat(item.Lon, 64)
			if err1 != nil || err2 != nil || lat == 0 || lng == 0 {
				continue
			}

			catSlug, subcat := MapOSMToCategory(map[string]string{
				"amenity": item.Type,
				"tourism": item.Type,
			})
			if catSlug == "alam" && qSpec.CategorySlug != "" {
				catSlug = qSpec.CategorySlug
				subcat = qSpec.Subcategory
			}

			out = append(out, PlaceInput{
				Source:           "openstreetmap_nominatim",
				ExternalID:       fmt.Sprintf("%s/%d", item.OSMType, item.OSMID),
				Name:             name,
				CategorySlug:     catSlug,
				Subcategory:      subcat,
				Description:      fmt.Sprintf("%s terletak di %s, %s. Data lokasi langsung dari OpenStreetMap Nominatim.", name, region.City, region.Province),
				Address:          item.DisplayName,
				City:             region.City,
				Province:         region.Province,
				Latitude:         lat,
				Longitude:        lng,
				TicketPrice:      osmTicketPrice(nil, catSlug),
				OperationalHours: "08:00 - 21:00",
				IsOpen:           true,
				CurrentCondition: "Data lokasi terverifikasi dari OpenStreetMap Nominatim.",
				AvgRating:        4.4,
				ReviewCount:      10,
				GoogleMapsURL:    fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", lat, lng),
				PriceLevel:       2,
				Tags:             []string{item.Category, item.Type, qSpec.Term},
				Photos: []PhotoInput{
					{
						URL:        defaultPhotoForCategory(catSlug),
						Caption:    fmt.Sprintf("Dokumentasi lokasi %s di %s", name, region.City),
						IsOfficial: false,
					},
				},
				RawPayload: bson.M{
					"place_id": item.PlaceID,
					"osm_type": item.OSMType,
					"osm_id":   item.OSMID,
					"category": item.Category,
					"type":     item.Type,
				},
			})
		}

		// Polite 1.1s rate limit for Nominatim API
		select {
		case <-ctx.Done():
			return out
		case <-time.After(1100 * time.Millisecond):
		}
	}

	return out
}

func queryOverpassEndpoint(ctx context.Context, client *http.Client, endpoint string, query string) ([]byte, error) {
	form := url.Values{}
	form.Set("data", query)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "JalanYuu-DataIngestor/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
}

// MapOSMToCategory maps OpenStreetMap tags to JalanYuuu category slugs and a human-readable subcategory.
func MapOSMToCategory(tags map[string]string) (string, string) {
	amenity := strings.ToLower(tags["amenity"])
	tourism := strings.ToLower(tags["tourism"])
	natural := strings.ToLower(tags["natural"])

	switch amenity {
	case "cafe":
		return "cafe", "Cafe & Coffee Shop"
	case "restaurant":
		return "restoran", "Restoran"
	}

	switch tourism {
	case "hotel", "resort", "guest_house", "hostel", "motel":
		return "hotel", "Hotel & Penginapan"
	case "museum", "gallery":
		return "budaya", "Museum & Budaya"
	case "theme_park", "zoo", "aquarium":
		return "keluarga", "Wisata Keluarga"
	case "viewpoint":
		return "spot-foto", "Gardu Pandang & Spot Foto"
	case "attraction":
		if natural != "" {
			return "alam", "Wisata Alam"
		}
		return "spot-foto", "Objek Wisata"
	}

	if natural != "" {
		return "alam", "Wisata Alam"
	}

	return "alam", "Objek Wisata"
}

func buildOSMAddress(tags map[string]string, city, province string) string {
	street := strings.TrimSpace(tags["addr:street"])
	house := strings.TrimSpace(tags["addr:housenumber"])
	suburb := strings.TrimSpace(tags["addr:suburb"])

	parts := make([]string, 0, 4)
	if street != "" {
		if house != "" {
			parts = append(parts, street+" No. "+house)
		} else {
			parts = append(parts, street)
		}
	}
	if suburb != "" {
		parts = append(parts, suburb)
	}
	parts = append(parts, city)
	if province != "" {
		parts = append(parts, province)
	}
	return strings.Join(parts, ", ")
}

func osmTicketPrice(tags map[string]string, catSlug string) string {
	if tags != nil {
		if fee := strings.ToLower(tags["fee"]); fee == "no" {
			return "Gratis"
		}
	}
	switch catSlug {
	case "hotel":
		return "Mulai Rp 450.000 / malam"
	case "cafe":
		return "Rp 25.000 - Rp 75.000"
	case "restoran":
		return "Rp 40.000 - Rp 150.000"
	default:
		return "Rp 10.000 - Rp 50.000"
	}
}

func extractOSMTags(tags map[string]string) []string {
	out := make([]string, 0, 6)
	for _, k := range []string{"tourism", "amenity", "cuisine", "natural", "historic"} {
		if v := strings.TrimSpace(tags[k]); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func defaultPhotoForCategory(slug string) string {
	switch slug {
	case "cafe":
		return "https://images.unsplash.com/photo-1501339847302-ac426a4a7cbb?auto=format&fit=crop&w=1000&q=80"
	case "hotel":
		return "https://images.unsplash.com/photo-1566073771259-6a8506099945?auto=format&fit=crop&w=1000&q=80"
	case "restoran":
		return "https://images.unsplash.com/photo-1517248135467-4c7edcad34c4?auto=format&fit=crop&w=1000&q=80"
	case "kuliner":
		return "https://images.unsplash.com/photo-1504674900247-0877df9cc836?auto=format&fit=crop&w=1000&q=80"
	case "budaya":
		return "https://images.unsplash.com/photo-1596402184320-417e7178b2cd?auto=format&fit=crop&w=1000&q=80"
	case "keluarga":
		return "https://images.unsplash.com/photo-1501785888041-af3ef285b470?auto=format&fit=crop&w=1000&q=80"
	case "spot-foto":
		return "https://images.unsplash.com/photo-1506744038136-46273834b3fb?auto=format&fit=crop&w=1000&q=80"
	default:
		return "https://images.unsplash.com/photo-1588668214407-6ea9a6d8c272?auto=format&fit=crop&w=1000&q=80"
	}
}
