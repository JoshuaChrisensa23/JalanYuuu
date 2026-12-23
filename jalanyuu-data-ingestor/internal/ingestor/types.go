package ingestor

import (
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// PhotoInput represents a photo to be stored in MongoDB destination_photos.
type PhotoInput struct {
	URL        string `json:"url"`
	Caption    string `json:"caption"`
	IsOfficial bool   `json:"is_official"`
}

// ReviewInput represents a sample review to be stored in PostgreSQL reviews.
type ReviewInput struct {
	Rating  int    `json:"rating"`
	Comment string `json:"comment"`
}

// PlaceInput is the unified place record collected from Curated JSON, Google Places API, or OpenStreetMap Overpass.
type PlaceInput struct {
	Source           string        `json:"source,omitempty"`
	ExternalID       string        `json:"external_id,omitempty"`
	Name             string        `json:"name"`
	CategorySlug     string        `json:"category_slug"`
	Subcategory      string        `json:"subcategory,omitempty"`
	Description      string        `json:"description"`
	Address          string        `json:"address"`
	City             string        `json:"city"`
	Province         string        `json:"province,omitempty"`
	Latitude         float64       `json:"latitude"`
	Longitude        float64       `json:"longitude"`
	TicketPrice      string        `json:"ticket_price"`
	OperationalHours string        `json:"operational_hours"`
	IsOpen           bool          `json:"is_open"`
	CurrentCondition string        `json:"current_condition"`
	AvgRating        float64       `json:"avg_rating"`
	ReviewCount      int           `json:"review_count"`
	Phone            string        `json:"phone,omitempty"`
	Website          string        `json:"website,omitempty"`
	GoogleMapsURL    string        `json:"google_maps_url,omitempty"`
	PriceLevel       int           `json:"price_level,omitempty"`
	Facilities       []string      `json:"facilities,omitempty"`
	Tags             []string      `json:"tags,omitempty"`
	Photos           []PhotoInput  `json:"photos,omitempty"`
	SampleReviews    []ReviewInput `json:"sample_reviews,omitempty"`
	RawPayload       bson.M        `json:"-"`
}

// IngestStats summarizes PostgreSQL and MongoDB write results.
type IngestStats struct {
	TotalProcessed        int            `json:"total_processed" bson:"total_processed"`
	PGDestinationsCreated int            `json:"pg_destinations_created" bson:"pg_destinations_created"`
	PGDestinationsUpdated int            `json:"pg_destinations_updated" bson:"pg_destinations_updated"`
	PGReviewsInserted     int            `json:"pg_reviews_inserted" bson:"pg_reviews_inserted"`
	MongoPhotosUpserted   int            `json:"mongo_photos_upserted" bson:"mongo_photos_upserted"`
	MongoMetaUpserted     int            `json:"mongo_meta_upserted" bson:"mongo_meta_upserted"`
	CategoryBreakdown     map[string]int `json:"category_breakdown" bson:"category_breakdown"`
}

// DeduplicatePlaces merges places by normalized (name, city), keeping higher-priority sources first.
func DeduplicatePlaces(places []PlaceInput) []PlaceInput {
	seen := make(map[string]int, len(places))
	out := make([]PlaceInput, 0, len(places))

	for _, p := range places {
		name := strings.TrimSpace(p.Name)
		city := strings.TrimSpace(p.City)
		if name == "" || city == "" {
			continue
		}
		key := strings.ToLower(name) + "|" + strings.ToLower(city)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = len(out)
		out = append(out, p)
	}
	return out
}
