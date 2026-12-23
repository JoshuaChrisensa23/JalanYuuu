package ingestor

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// LoadKaggleTourismCSV reads and normalizes the Kaggle Indonesia Tourism Destination CSV dataset.
func LoadKaggleTourismCSV(filePath string) ([]PlaceInput, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("open kaggle csv %s: %w", filePath, err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	reader.FieldsPerRecord = -1 // allow trailing empty columns in some Kaggle mirrors

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read kaggle csv header: %w", err)
	}

	colIdx := make(map[string]int, len(header))
	for i, h := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))
		if key != "" {
			colIdx[key] = i
		}
	}

	getCol := func(row []string, name string) string {
		idx, ok := colIdx[name]
		if !ok || idx < 0 || idx >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[idx])
	}

	var places []PlaceInput
	for {
		row, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			continue
		}

		name := getCol(row, "place_name")
		city := getCol(row, "city")
		if name == "" || city == "" {
			continue
		}

		lat, errLat := strconv.ParseFloat(getCol(row, "lat"), 64)
		lng, errLng := strconv.ParseFloat(getCol(row, "long"), 64)
		if errLat != nil || errLng != nil {
			continue
		}
		// Ensure coordinates fall within Indonesia bounding box
		if lat < -11.5 || lat > 6.5 || lng < 94.5 || lng > 141.5 {
			continue
		}

		placeID := getCol(row, "place_id")
		rawCat := getCol(row, "category")
		catSlug := MapKaggleCategoryToSlug(rawCat)
		desc := getCol(row, "description")
		if desc == "" {
			desc = fmt.Sprintf("%s adalah destinasi wisata %s populer di %s.", name, rawCat, city)
		}

		priceInt, _ := strconv.Atoi(getCol(row, "price"))
		rating := parseKaggleRating(getCol(row, "rating"))
		timeMinutes, _ := strconv.Atoi(getCol(row, "time_minutes"))

		province := mapKaggleCityToProvince(city)
		address := fmt.Sprintf("%s, %s", city, province)

		places = append(places, PlaceInput{
			Source:           "kaggle_indonesia_tourism",
			ExternalID:       "kaggle_" + placeID,
			Name:             name,
			CategorySlug:     catSlug,
			Subcategory:      rawCat,
			Description:      desc,
			Address:          address,
			City:             city,
			Province:         province,
			Latitude:         lat,
			Longitude:        lng,
			TicketPrice:      FormatRupiah(priceInt),
			OperationalHours: "08:00 - 17:00 WIB",
			IsOpen:           true,
			CurrentCondition: "Data terkurasi dari Kaggle Indonesia Tourism Destination.",
			AvgRating:        rating,
			ReviewCount:      25,
			GoogleMapsURL:    fmt.Sprintf("https://maps.google.com/?q=%.6f,%.6f", lat, lng),
			PriceLevel:       kagglePriceLevel(priceInt),
			Tags:             []string{"indonesia-tourism", strings.ToLower(rawCat), strings.ToLower(city)},
			Photos: []PhotoInput{
				{
					URL:        defaultPhotoForCategory(catSlug),
					Caption:    fmt.Sprintf("Dokumentasi %s di %s", name, city),
					IsOfficial: false,
				},
			},
			RawPayload: bson.M{
				"kaggle_place_id": placeID,
				"kaggle_category": rawCat,
				"time_minutes":    timeMinutes,
				"raw_price_idr":   priceInt,
			},
		})
	}

	return places, nil
}

// MapKaggleCategoryToSlug maps Kaggle Indonesia Tourism categories to JalanYuuu category slugs.
func MapKaggleCategoryToSlug(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "bahari", "cagar alam":
		return "alam"
	case "budaya", "tempat ibadah":
		return "budaya"
	case "taman hiburan":
		return "keluarga"
	case "pusat perbelanjaan":
		return "kuliner"
	default:
		return "spot-foto"
	}
}

// FormatRupiah formats an integer IDR amount into a human-readable ticket price string.
func FormatRupiah(amount int) string {
	if amount <= 0 {
		return "Gratis"
	}
	s := strconv.Itoa(amount)
	n := len(s)
	if n <= 3 {
		return "Rp " + s
	}
	var parts []string
	for n > 3 {
		parts = append([]string{s[n-3 : n]}, parts...)
		n -= 3
	}
	parts = append([]string{s[:n]}, parts...)
	return "Rp " + strings.Join(parts, ".")
}

func parseKaggleRating(raw string) float64 {
	val, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || val <= 0 {
		return 4.5
	}
	if val > 5.0 {
		val = val / 10.0
	}
	if val > 5.0 {
		val = 5.0
	}
	return float64(int(val*10)) / 10.0
}

func mapKaggleCityToProvince(city string) string {
	switch strings.ToLower(strings.TrimSpace(city)) {
	case "jakarta":
		return "DKI Jakarta"
	case "yogyakarta":
		return "DI Yogyakarta"
	case "bandung":
		return "Jawa Barat"
	case "semarang":
		return "Jawa Tengah"
	case "surabaya":
		return "Jawa Timur"
	default:
		return "Indonesia"
	}
}

func kagglePriceLevel(price int) int {
	switch {
	case price <= 0:
		return 0
	case price <= 30000:
		return 1
	case price <= 150000:
		return 2
	case price <= 400000:
		return 3
	default:
		return 4
	}
}
