package services

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// GeocodeResult represents a standardized forward or reverse geocoding response.
type GeocodeResult struct {
	Provider         string  `json:"provider"` // google | nominatim
	PlaceID          string  `json:"place_id,omitempty"`
	FormattedAddress string  `json:"formatted_address"`
	Latitude         float64 `json:"latitude"`
	Longitude        float64 `json:"longitude"`
	Subdistrict      string  `json:"subdistrict,omitempty"`
	City             string  `json:"city,omitempty"`
	Province         string  `json:"province,omitempty"`
	PostalCode       string  `json:"postal_code,omitempty"`
	Country          string  `json:"country,omitempty"`
}

// ForwardGeocode converts an address or place query into geographic coordinates.
// Uses Google Maps Geocoding API when apiKey is configured, otherwise falls back to OSM Nominatim.
func ForwardGeocode(ctx context.Context, apiKey, query, region string) ([]GeocodeResult, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("query cannot be empty")
	}
	if strings.TrimSpace(region) == "" {
		region = "id"
	}

	if strings.TrimSpace(apiKey) != "" {
		results, err := googleForwardGeocode(ctx, apiKey, query, region)
		if err == nil && len(results) > 0 {
			return results, nil
		}
	}

	return nominatimForwardGeocode(ctx, query, region)
}

// ReverseGeocode converts latitude/longitude into a human-readable address and administrative components.
// Uses Google Maps Geocoding API when apiKey is configured, otherwise falls back to OSM Nominatim.
func ReverseGeocode(ctx context.Context, apiKey string, lat, lng float64) (*GeocodeResult, error) {
	if strings.TrimSpace(apiKey) != "" {
		res, err := googleReverseGeocode(ctx, apiKey, lat, lng)
		if err == nil && res != nil {
			return res, nil
		}
	}

	return nominatimReverseGeocode(ctx, lat, lng)
}

type googleGeocodeResponse struct {
	Status       string `json:"status"`
	ErrorMessage string `json:"error_message"`
	Results      []struct {
		PlaceID           string `json:"place_id"`
		FormattedAddress  string `json:"formatted_address"`
		AddressComponents []struct {
			LongName string   `json:"long_name"`
			Types    []string `json:"types"`
		} `json:"address_components"`
		Geometry struct {
			Location struct {
				Lat float64 `json:"lat"`
				Lng float64 `json:"lng"`
			} `json:"location"`
		} `json:"geometry"`
	} `json:"results"`
}

func googleForwardGeocode(ctx context.Context, apiKey, query, region string) ([]GeocodeResult, error) {
	u := fmt.Sprintf(
		"https://maps.googleapis.com/maps/api/geocode/json?address=%s&region=%s&language=id&key=%s",
		url.QueryEscape(query),
		url.QueryEscape(region),
		url.QueryEscape(apiKey),
	)
	return callGoogleGeocode(ctx, u)
}

func googleReverseGeocode(ctx context.Context, apiKey string, lat, lng float64) (*GeocodeResult, error) {
	u := fmt.Sprintf(
		"https://maps.googleapis.com/maps/api/geocode/json?latlng=%f,%f&language=id&key=%s",
		lat, lng, url.QueryEscape(apiKey),
	)
	results, err := callGoogleGeocode(ctx, u)
	if err != nil || len(results) == 0 {
		return nil, err
	}
	return &results[0], nil
}

func callGoogleGeocode(ctx context.Context, endpoint string) ([]GeocodeResult, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var parsed googleGeocodeResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, err
	}
	if parsed.Status != "OK" && parsed.Status != "ZERO_RESULTS" {
		return nil, fmt.Errorf("google geocode error: %s (%s)", parsed.Status, parsed.ErrorMessage)
	}

	out := make([]GeocodeResult, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		item := GeocodeResult{
			Provider:         "google",
			PlaceID:          r.PlaceID,
			FormattedAddress: r.FormattedAddress,
			Latitude:         r.Geometry.Location.Lat,
			Longitude:        r.Geometry.Location.Lng,
		}
		for _, comp := range r.AddressComponents {
			for _, t := range comp.Types {
				switch t {
				case "administrative_area_level_3", "sublocality_level_1":
					if item.Subdistrict == "" {
						item.Subdistrict = comp.LongName
					}
				case "administrative_area_level_2", "locality":
					if item.City == "" {
						item.City = comp.LongName
					}
				case "administrative_area_level_1":
					item.Province = comp.LongName
				case "postal_code":
					item.PostalCode = comp.LongName
				case "country":
					item.Country = comp.LongName
				}
			}
		}
		out = append(out, item)
	}
	return out, nil
}

type nominatimItem struct {
	PlaceID     int64  `json:"place_id"`
	Lat         string `json:"lat"`
	Lon         string `json:"lon"`
	DisplayName string `json:"display_name"`
	Address     struct {
		Suburb        string `json:"suburb"`
		Village       string `json:"village"`
		Town          string `json:"town"`
		City          string `json:"city"`
		County        string `json:"county"`
		State         string `json:"state"`
		Postcode      string `json:"postcode"`
		Country       string `json:"country"`
		CityDistrict  string `json:"city_district"`
		StateDistrict string `json:"state_district"`
	} `json:"address"`
}

func nominatimForwardGeocode(ctx context.Context, query, region string) ([]GeocodeResult, error) {
	u := fmt.Sprintf(
		"https://nominatim.openstreetmap.org/search?format=jsonv2&addressdetails=1&limit=5&countrycodes=%s&q=%s",
		url.QueryEscape(region),
		url.QueryEscape(query),
	)
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "JalanYuuu-BE/1.0 (contact@jalanyuu.id)")
	req.Header.Set("Accept-Language", "id")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var items []nominatimItem
	if err := json.Unmarshal(body, &items); err != nil {
		return nil, err
	}

	results := make([]GeocodeResult, 0, len(items))
	for _, item := range items {
		results = append(results, mapNominatimItem(item))
	}
	return results, nil
}

func nominatimReverseGeocode(ctx context.Context, lat, lng float64) (*GeocodeResult, error) {
	u := fmt.Sprintf(
		"https://nominatim.openstreetmap.org/reverse?format=jsonv2&addressdetails=1&lat=%f&lon=%f",
		lat, lng,
	)
	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "JalanYuuu-BE/1.0 (contact@jalanyuu.id)")
	req.Header.Set("Accept-Language", "id")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}

	var item nominatimItem
	if err := json.Unmarshal(body, &item); err != nil {
		return nil, err
	}
	res := mapNominatimItem(item)
	return &res, nil
}

func mapNominatimItem(item nominatimItem) GeocodeResult {
	lat, _ := strconv.ParseFloat(item.Lat, 64)
	lng, _ := strconv.ParseFloat(item.Lon, 64)

	city := firstNonEmpty(item.Address.City, item.Address.Town, item.Address.County, item.Address.StateDistrict)
	subdistrict := firstNonEmpty(item.Address.CityDistrict, item.Address.Suburb, item.Address.Village)

	return GeocodeResult{
		Provider:         "nominatim",
		PlaceID:          strconv.FormatInt(item.PlaceID, 10),
		FormattedAddress: item.DisplayName,
		Latitude:         lat,
		Longitude:        lng,
		Subdistrict:      subdistrict,
		City:             city,
		Province:         item.Address.State,
		PostalCode:       item.Address.Postcode,
		Country:          item.Address.Country,
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
