package ingestor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

const googlePlacesSearchURL = "https://places.googleapis.com/v1/places:searchText"

type googleQuerySpec struct {
	Query        string
	City         string
	Province     string
	CategorySlug string
}

var defaultGoogleQueries = []googleQuerySpec{
	{Query: "wisata alam populer Bandung Bogor", City: "Bandung", Province: "Jawa Barat", CategorySlug: "alam"},
	{Query: "wisata alam populer Bali Ubud Nusa Penida", City: "Gianyar", Province: "Bali", CategorySlug: "alam"},
	{Query: "wisata alam populer Lombok Labuan Bajo", City: "Lombok Tengah", Province: "Nusa Tenggara Barat", CategorySlug: "alam"},
	{Query: "wisata alam populer Malang Bromo Danau Toba", City: "Malang", Province: "Jawa Timur", CategorySlug: "alam"},
	{Query: "cafe populer Jakarta Selatan Bandung", City: "Jakarta Selatan", Province: "DKI Jakarta", CategorySlug: "cafe"},
	{Query: "cafe estetik Yogyakarta Semarang Surabaya", City: "Yogyakarta", Province: "DI Yogyakarta", CategorySlug: "cafe"},
	{Query: "coffee shop populer Bali Ubud Seminyak", City: "Badung", Province: "Bali", CategorySlug: "cafe"},
	{Query: "hotel terbaik Jakarta Bandung Bogor", City: "Jakarta Pusat", Province: "DKI Jakarta", CategorySlug: "hotel"},
	{Query: "hotel resort terbaik Bali Lombok", City: "Badung", Province: "Bali", CategorySlug: "hotel"},
	{Query: "hotel terbaik Yogyakarta Solo Surabaya", City: "Yogyakarta", Province: "DI Yogyakarta", CategorySlug: "hotel"},
	{Query: "restoran terkenal Jakarta Bali Bandung", City: "Jakarta Selatan", Province: "DKI Jakarta", CategorySlug: "restoran"},
	{Query: "restoran khas Yogyakarta Semarang Surabaya", City: "Surabaya", Province: "Jawa Timur", CategorySlug: "restoran"},
	{Query: "kuliner legendaris Makassar Palembang Medan", City: "Makassar", Province: "Sulawesi Selatan", CategorySlug: "kuliner"},
	{Query: "kuliner khas Solo Semarang Bandung", City: "Surakarta", Province: "Jawa Tengah", CategorySlug: "kuliner"},
	{Query: "candi museum budaya Yogyakarta Magelang Solo", City: "Magelang", Province: "Jawa Tengah", CategorySlug: "budaya"},
	{Query: "museum situs sejarah Jakarta Bali Palembang", City: "Jakarta Barat", Province: "DKI Jakarta", CategorySlug: "budaya"},
	{Query: "taman hiburan kebun binatang keluarga Indonesia", City: "Batu", Province: "Jawa Timur", CategorySlug: "keluarga"},
	{Query: "wisata keluarga Bogor Bandung Jakarta", City: "Bogor", Province: "Jawa Barat", CategorySlug: "keluarga"},
	{Query: "spot foto wisata populer Yogyakarta Bali", City: "Gunungkidul", Province: "DI Yogyakarta", CategorySlug: "spot-foto"},
	{Query: "spot foto pemandangan populer Bandung Makassar Balikpapan", City: "Balikpapan", Province: "Kalimantan Timur", CategorySlug: "spot-foto"},
}

type googleSearchRequest struct {
	TextQuery      string `json:"textQuery"`
	LanguageCode   string `json:"languageCode"`
	RegionCode     string `json:"regionCode"`
	MaxResultCount int    `json:"maxResultCount"`
}

type googleSearchResponse struct {
	Places []googlePlace `json:"places"`
}

type googleAddressComponent struct {
	LongText  string   `json:"longText"`
	ShortText string   `json:"shortText"`
	Types     []string `json:"types"`
}

type googlePhoto struct {
	Name     string `json:"name"`
	WidthPx  int    `json:"widthPx"`
	HeightPx int    `json:"heightPx"`
}

type googlePlace struct {
	ID                  string                   `json:"id"`
	FormattedAddress    string                   `json:"formattedAddress"`
	AddressComponents   []googleAddressComponent `json:"addressComponents"`
	NationalPhoneNumber string                   `json:"nationalPhoneNumber"`
	WebsiteURI          string                   `json:"websiteUri"`
	GoogleMapsURI       string                   `json:"googleMapsUri"`
	Rating              float64                  `json:"rating"`
	UserRatingCount     int                      `json:"userRatingCount"`
	PrimaryType         string                   `json:"primaryType"`
	Types               []string                 `json:"types"`
	PriceLevel          string                   `json:"priceLevel"`
	Photos              []googlePhoto            `json:"photos"`
	DisplayName         struct {
		Text string `json:"text"`
	} `json:"displayName"`
	Location struct {
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
	} `json:"location"`
	RegularOpeningHours struct {
		OpenNow             bool     `json:"openNow"`
		WeekdayDescriptions []string `json:"weekdayDescriptions"`
	} `json:"regularOpeningHours"`
	EditorialSummary struct {
		Text string `json:"text"`
	} `json:"editorialSummary"`
}

// FetchFromGooglePlaces queries Google Places API (New) Text Search for Indonesian destinations.
func FetchFromGooglePlaces(ctx context.Context, apiKey string, limitPerQuery int, fetchPhotos bool) ([]PlaceInput, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, nil
	}
	if limitPerQuery <= 0 || limitPerQuery > 20 {
		limitPerQuery = 10
	}

	client := &http.Client{Timeout: 15 * time.Second}
	fieldMask := "places.id,places.displayName,places.formattedAddress,places.addressComponents,places.location,places.rating,places.userRatingCount,places.primaryType,places.types,places.regularOpeningHours,places.priceLevel,places.nationalPhoneNumber,places.websiteUri,places.googleMapsUri,places.editorialSummary,places.photos"

	var results []PlaceInput
	for _, spec := range defaultGoogleQueries {
		reqBody, err := json.Marshal(googleSearchRequest{
			TextQuery:      spec.Query,
			LanguageCode:   "id",
			RegionCode:     "ID",
			MaxResultCount: limitPerQuery,
		})
		if err != nil {
			continue
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, googlePlacesSearchURL, bytes.NewReader(reqBody))
		if err != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Goog-Api-Key", apiKey)
		req.Header.Set("X-Goog-FieldMask", fieldMask)

		resp, err := client.Do(req)
		if err != nil {
			log.Printf("warning: google places query %q failed: %v", spec.Query, err)
			continue
		}

		bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			log.Printf("warning: google places query %q returned HTTP %d", spec.Query, resp.StatusCode)
			continue
		}

		var parsed googleSearchResponse
		if err := json.Unmarshal(bodyBytes, &parsed); err != nil {
			log.Printf("warning: decode google places response failed: %v", err)
			continue
		}

		for _, gp := range parsed.Places {
			name := strings.TrimSpace(gp.DisplayName.Text)
			if name == "" || gp.Location.Latitude == 0 || gp.Location.Longitude == 0 {
				continue
			}

			catSlug := MapGoogleTypeToCategory(gp.PrimaryType, gp.Types, spec.CategorySlug)
			hours := "08:00 - 21:00 WIB"
			if len(gp.RegularOpeningHours.WeekdayDescriptions) > 0 {
				hours = gp.RegularOpeningHours.WeekdayDescriptions[0]
			}
			desc := strings.TrimSpace(gp.EditorialSummary.Text)
			if desc == "" {
				desc = fmt.Sprintf("%s berlokasi di %s, Indonesia.", name, gp.FormattedAddress)
			}

			isOpen := true
			if len(gp.RegularOpeningHours.WeekdayDescriptions) > 0 {
				isOpen = gp.RegularOpeningHours.OpenNow
			}

			city, province := ExtractCityProvinceFromGoogle(gp.AddressComponents, spec.City, spec.Province)

			photoURL := defaultPhotoForCategory(catSlug)
			photoCaption := fmt.Sprintf("Foto lokasi %s", name)
			isOfficialPhoto := false
			if fetchPhotos && len(gp.Photos) > 0 {
				if resolved := resolveGooglePhotoURI(ctx, client, apiKey, gp.Photos[0].Name); resolved != "" {
					photoURL = resolved
					photoCaption = fmt.Sprintf("Foto Google Places - %s", name)
					isOfficialPhoto = true
				}
			}

			results = append(results, PlaceInput{
				Source:           "google_places",
				ExternalID:       gp.ID,
				Name:             name,
				CategorySlug:     catSlug,
				Subcategory:      gp.PrimaryType,
				Description:      desc,
				Address:          gp.FormattedAddress,
				City:             city,
				Province:         province,
				Latitude:         gp.Location.Latitude,
				Longitude:        gp.Location.Longitude,
				TicketPrice:      priceLevelToLabel(gp.PriceLevel),
				OperationalHours: hours,
				IsOpen:           isOpen,
				CurrentCondition: "Data tersinkronisasi dari Google Places API.",
				AvgRating:        gp.Rating,
				ReviewCount:      gp.UserRatingCount,
				Phone:            gp.NationalPhoneNumber,
				Website:          gp.WebsiteURI,
				GoogleMapsURL:    gp.GoogleMapsURI,
				PriceLevel:       parseGooglePriceLevel(gp.PriceLevel),
				Tags:             gp.Types,
				Photos: []PhotoInput{
					{
						URL:        photoURL,
						Caption:    photoCaption,
						IsOfficial: isOfficialPhoto,
					},
				},
				RawPayload: bson.M{
					"google_place_id": gp.ID,
					"primary_type":    gp.PrimaryType,
					"types":           gp.Types,
					"price_level":     gp.PriceLevel,
				},
			})
		}
	}

	return results, nil
}

// MapGoogleTypeToCategory maps Google Places primaryType/types to JalanYuuu category slugs.
func MapGoogleTypeToCategory(primaryType string, types []string, fallback string) string {
	candidates := append([]string{primaryType}, types...)
	for _, t := range candidates {
		switch strings.ToLower(t) {
		case "cafe", "coffee_shop", "bakery":
			return "cafe"
		case "hotel", "lodging", "resort_hotel", "bed_and_breakfast", "motel":
			return "hotel"
		case "restaurant", "fine_dining_restaurant", "seafood_restaurant", "indonesian_restaurant":
			return "restoran"
		case "museum", "historical_landmark", "hindu_temple", "buddhist_temple", "cultural_landmark":
			return "budaya"
		case "amusement_park", "zoo", "aquarium", "water_park":
			return "keluarga"
		case "national_park", "park", "natural_feature", "beach", "hiking_area", "campground":
			return "alam"
		case "tourist_attraction", "observation_deck", "scenic_spot":
			return "spot-foto"
		}
	}
	if fallback != "" {
		return fallback
	}
	return "alam"
}

func parseGooglePriceLevel(raw string) int {
	switch raw {
	case "PRICE_LEVEL_FREE":
		return 0
	case "PRICE_LEVEL_INEXPENSIVE":
		return 1
	case "PRICE_LEVEL_MODERATE":
		return 2
	case "PRICE_LEVEL_EXPENSIVE":
		return 3
	case "PRICE_LEVEL_VERY_EXPENSIVE":
		return 4
	default:
		return 2
	}
}

func priceLevelToLabel(raw string) string {
	switch raw {
	case "PRICE_LEVEL_FREE":
		return "Gratis"
	case "PRICE_LEVEL_INEXPENSIVE":
		return "Rp 15.000 - Rp 50.000"
	case "PRICE_LEVEL_MODERATE":
		return "Rp 50.000 - Rp 150.000"
	case "PRICE_LEVEL_EXPENSIVE":
		return "Rp 150.000 - Rp 500.000"
	case "PRICE_LEVEL_VERY_EXPENSIVE":
		return "Di atas Rp 500.000"
	default:
		return "Bervariasi"
	}
}

// ExtractCityProvinceFromGoogle extracts normalized Indonesian city and province names from Google addressComponents.
func ExtractCityProvinceFromGoogle(components []googleAddressComponent, fallbackCity, fallbackProvince string) (string, string) {
	var admin2, locality, admin3, admin1 string
	for _, comp := range components {
		text := strings.TrimSpace(comp.LongText)
		if text == "" {
			continue
		}
		for _, t := range comp.Types {
			switch t {
			case "administrative_area_level_2":
				if admin2 == "" {
					admin2 = text
				}
			case "locality":
				if locality == "" {
					locality = text
				}
			case "administrative_area_level_3":
				if admin3 == "" {
					admin3 = text
				}
			case "administrative_area_level_1":
				if admin1 == "" {
					admin1 = text
				}
			}
		}
	}

	city := admin2
	if city == "" {
		city = locality
	}
	if city == "" {
		city = admin3
	}
	city = normalizeIndonesianCity(city)
	if city == "" {
		city = fallbackCity
	}

	province := normalizeIndonesianProvince(admin1)
	if province == "" {
		province = fallbackProvince
	}

	return city, province
}

func normalizeIndonesianCity(raw string) string {
	s := strings.TrimSpace(raw)
	lower := strings.ToLower(s)
	switch {
	case strings.HasPrefix(lower, "kota "):
		s = strings.TrimSpace(s[5:])
	case strings.HasPrefix(lower, "kabupaten "):
		s = strings.TrimSpace(s[10:])
	case strings.HasPrefix(lower, "kab. "):
		s = strings.TrimSpace(s[5:])
	}
	return s
}

func normalizeIndonesianProvince(raw string) string {
	s := strings.TrimSpace(raw)
	switch strings.ToLower(s) {
	case "daerah khusus ibukota jakarta":
		return "DKI Jakarta"
	case "daerah istimewa yogyakarta":
		return "DI Yogyakarta"
	default:
		return s
	}
}

func resolveGooglePhotoURI(ctx context.Context, client *http.Client, apiKey string, photoName string) string {
	clean := strings.TrimSpace(photoName)
	if !strings.HasPrefix(clean, "places/") || strings.Contains(clean, "..") || strings.ContainsAny(clean, "?&#") {
		return ""
	}

	mediaURL := "https://places.googleapis.com/v1/" + clean + "/media?maxWidthPx=1000&skipHttpRedirect=true"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mediaURL, nil)
	if err != nil {
		return ""
	}
	req.Header.Set("X-Goog-Api-Key", apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	if err != nil {
		return ""
	}

	var parsed struct {
		PhotoURI string `json:"photoUri"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return ""
	}
	if strings.HasPrefix(parsed.PhotoURI, "https://") {
		return parsed.PhotoURI
	}
	return ""
}
