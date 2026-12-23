package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

// Role constants
const (
	RoleUser  = "user"
	RoleOwner = "owner"
	RoleAdmin = "admin"
)

// Level constants
const (
	LevelNewBee   = 1
	LevelLooker   = 2
	LevelReviewer = 3
	LevelGuider   = 4
	LevelTraveler = 5
)

// LevelNames maps numeric levels to PRD level names.
var LevelNames = map[int]string{
	LevelNewBee:   "NewBee",
	LevelLooker:   "Looker",
	LevelReviewer: "Reviewer",
	LevelGuider:   "Guider",
	LevelTraveler: "Traveler",
}

// Destination / Claim / Report status constants
const (
	StatusPending   = "pending"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusActive    = "active"
	StatusHidden    = "hidden"
	StatusOngoing   = "ongoing"
	StatusCompleted = "completed"
	StatusResolved  = "resolved"
	StatusDismissed = "dismissed"
)

// OfferingType constants for category-specific destination items (menus, room tiers, ticket tiers, etc.)
const (
	OfferingMenuItem   = "menu_item"   // Restoran, Cafe, Kuliner
	OfferingRoomTier   = "room_tier"   // Hotel, Resort, Penginapan
	OfferingTicketTier = "ticket_tier" // Alam, Budaya, Keluarga, Spot Foto, Hiburan
	OfferingPackage    = "package"     // Paket bundling / promo
	OfferingFacility   = "facility"    // Sewa alat / fasilitas tambahan
)

// Geofence constants
const (
	FenceTypeCircle  = "circle"
	FenceTypePolygon = "polygon"

	GeofenceEventEnter = "enter"
	GeofenceEventExit  = "exit"
	GeofenceEventDwell = "dwell"
)

// GeoPoint represents a latitude/longitude pair for polygon geofences.
type GeoPoint struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// GeoPointSlice stores a slice of GeoPoint as JSON in PostgreSQL.
type GeoPointSlice []GeoPoint

// Value implements driver.Valuer for GeoPointSlice.
func (g GeoPointSlice) Value() (driver.Value, error) {
	if len(g) == 0 {
		return "[]", nil
	}
	b, err := json.Marshal(g)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner for GeoPointSlice.
func (g *GeoPointSlice) Scan(value interface{}) error {
	if value == nil {
		*g = nil
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("unsupported type for GeoPointSlice")
	}
	if len(bytes) == 0 {
		*g = nil
		return nil
	}
	return json.Unmarshal(bytes, g)
}

// JSONMap stores arbitrary key-value attributes as JSON in PostgreSQL.
type JSONMap map[string]interface{}

// Value implements driver.Valuer for JSONMap.
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return "{}", nil
	}
	b, err := json.Marshal(j)
	if err != nil {
		return nil, err
	}
	return string(b), nil
}

// Scan implements sql.Scanner for JSONMap.
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}
	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return errors.New("unsupported type for JSONMap")
	}
	if len(bytes) == 0 {
		*j = make(JSONMap)
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// User represents a registered JalanYuuu account (User, Owner, or Admin).
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:120;not null" json:"name"`
	Email        string    `gorm:"size:160;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"not null" json:"-"`
	Role         string    `gorm:"size:20;default:user;not null" json:"role"`
	Level        int       `gorm:"default:1;not null" json:"level"`
	LevelName    string    `gorm:"size:30;default:NewBee;not null" json:"level_name"`
	Preferences  string    `gorm:"type:text" json:"preferences,omitempty"` // Comma-separated category slugs for Top 10 personalization
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Category represents a destination category with a custom map icon (Alam, Kuliner, Budaya, Keluarga, Spot Foto).
type Category struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"size:80;uniqueIndex;not null" json:"name"`
	Slug        string    `gorm:"size:80;uniqueIndex;not null" json:"slug"`
	IconKey     string    `gorm:"size:60;not null" json:"icon_key"`
	IconURL     string    `gorm:"size:255" json:"icon_url"`
	Description string    `gorm:"size:255" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Destination represents a tourist spot or culinary place on the map.
type Destination struct {
	ID                   uint       `gorm:"primaryKey" json:"id"`
	OwnerID              *uint      `gorm:"index" json:"owner_id,omitempty"`
	Owner                *User      `gorm:"foreignKey:OwnerID" json:"owner,omitempty"`
	CategoryID           uint       `gorm:"index;not null" json:"category_id"`
	Category             Category   `gorm:"foreignKey:CategoryID" json:"category"`
	Name                 string     `gorm:"size:160;not null" json:"name"`
	Description          string     `gorm:"type:text" json:"description"`
	Address              string     `gorm:"size:255;not null" json:"address"`
	City                 string     `gorm:"size:100;index;not null" json:"city"`
	Latitude             float64    `gorm:"not null;index" json:"latitude"`
	Longitude            float64    `gorm:"not null;index" json:"longitude"`
	TicketPrice          string     `gorm:"size:100" json:"ticket_price"`
	OperationalHours     string     `gorm:"size:120" json:"operational_hours"`
	IsOpen               bool       `gorm:"default:true" json:"is_open"`
	CurrentCondition     string     `gorm:"size:255" json:"current_condition"`
	ConditionUpdatedAt   *time.Time `json:"condition_updated_at,omitempty"`
	ConditionUpdatedByID *uint      `json:"condition_updated_by_id,omitempty"`
	AvgRating            float64    `gorm:"default:0" json:"avg_rating"`
	ReviewCount          int        `gorm:"default:0" json:"review_count"`
	Status               string     `gorm:"size:20;default:approved;index" json:"status"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

// SavedDestination stores a user's bookmarked destination, optionally grouped into folders (Looker+).
type SavedDestination struct {
	ID            uint        `gorm:"primaryKey" json:"id"`
	UserID        uint        `gorm:"uniqueIndex:idx_user_dest;not null" json:"user_id"`
	DestinationID uint        `gorm:"uniqueIndex:idx_user_dest;not null" json:"destination_id"`
	Destination   Destination `gorm:"foreignKey:DestinationID" json:"destination"`
	FolderName    string      `gorm:"size:80;default:Favorit" json:"folder_name"`
	CreatedAt     time.Time   `json:"created_at"`
}

// Review stores a user's rating and review for a destination, plus optional Owner reply.
type Review struct {
	ID             uint       `gorm:"primaryKey" json:"id"`
	UserID         uint       `gorm:"index;not null" json:"user_id"`
	User           User       `gorm:"foreignKey:UserID" json:"user"`
	DestinationID  uint       `gorm:"index;not null" json:"destination_id"`
	Rating         int        `gorm:"not null" json:"rating"`
	Comment        string     `gorm:"type:text;not null" json:"comment"`
	OwnerReply     string     `gorm:"type:text" json:"owner_reply,omitempty"`
	OwnerRepliedAt *time.Time `json:"owner_replied_at,omitempty"`
	IsReported     bool       `gorm:"default:false" json:"is_reported"`
	Status         string     `gorm:"size:20;default:active" json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Trip tracks a user's journey to a destination for Guider / Traveler progression.
type Trip struct {
	ID               uint        `gorm:"primaryKey" json:"id"`
	UserID           uint        `gorm:"index;not null" json:"user_id"`
	DestinationID    uint        `gorm:"index;not null" json:"destination_id"`
	Destination      Destination `gorm:"foreignKey:DestinationID" json:"destination"`
	StartLat         float64     `gorm:"not null" json:"start_lat"`
	StartLng         float64     `gorm:"not null" json:"start_lng"`
	EndLat           float64     `gorm:"not null" json:"end_lat"`
	EndLng           float64     `gorm:"not null" json:"end_lng"`
	DistanceKm       float64     `gorm:"default:0" json:"distance_km"`
	EstimatedMinutes int         `gorm:"default:0" json:"estimated_minutes"`
	Status           string      `gorm:"size:20;default:ongoing" json:"status"`
	StartedAt        time.Time   `json:"started_at"`
	CompletedAt      *time.Time  `json:"completed_at,omitempty"`
}

// OwnerClaim stores confidential ownership proof submitted by a user and reviewed by Admin.
type OwnerClaim struct {
	ID                 uint       `gorm:"primaryKey" json:"id"`
	UserID             uint       `gorm:"index;not null" json:"user_id"`
	User               User       `gorm:"foreignKey:UserID" json:"user"`
	DestinationID      *uint      `gorm:"index" json:"destination_id,omitempty"`
	ClaimType          string     `gorm:"size:30;not null" json:"claim_type"` // claim_existing | register_new
	ProposedName       string     `gorm:"size:160" json:"proposed_name,omitempty"`
	ProposedCategoryID *uint      `json:"proposed_category_id,omitempty"`
	ProposedAddress    string     `gorm:"size:255" json:"proposed_address,omitempty"`
	ProposedCity       string     `gorm:"size:100" json:"proposed_city,omitempty"`
	ProposedLat        float64    `json:"proposed_lat,omitempty"`
	ProposedLng        float64    `json:"proposed_lng,omitempty"`
	ProofDocURL        string     `gorm:"size:500;not null" json:"proof_doc_url"`
	ProofNotes         string     `gorm:"type:text" json:"proof_notes"`
	Status             string     `gorm:"size:20;default:pending;index" json:"status"`
	AdminNotes         string     `gorm:"type:text" json:"admin_notes,omitempty"`
	ReviewedBy         *uint      `json:"reviewed_by,omitempty"`
	ReviewedAt         *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// Report stores moderation reports against reviews or gallery photos.
type Report struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	ReporterID uint       `gorm:"index;not null" json:"reporter_id"`
	TargetType string     `gorm:"size:20;not null" json:"target_type"` // review | photo
	TargetID   string     `gorm:"size:64;not null" json:"target_id"`
	Reason     string     `gorm:"type:text;not null" json:"reason"`
	Status     string     `gorm:"size:20;default:pending;index" json:"status"`
	ReviewedBy *uint      `json:"reviewed_by,omitempty"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// DestinationPhoto is stored in MongoDB for Gallery Wisata with priority sorting.
type DestinationPhoto struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	DestinationID uint          `bson:"destination_id" json:"destination_id"`
	UploaderID    uint          `bson:"uploader_id" json:"uploader_id"`
	UploaderName  string        `bson:"uploader_name" json:"uploader_name"`
	UploaderRole  string        `bson:"uploader_role" json:"uploader_role"`
	UploaderLevel int           `bson:"uploader_level" json:"uploader_level"`
	URL           string        `bson:"url" json:"url"`
	Caption       string        `bson:"caption" json:"caption"`
	IsOfficial    bool          `bson:"is_official" json:"is_official"`
	IsReported    bool          `bson:"is_reported" json:"is_reported"`
	Status        string        `bson:"status" json:"status"`
	CreatedAt     time.Time     `bson:"created_at" json:"created_at"`
}

// DestinationMetadata stores flexible external source metadata in MongoDB.
type DestinationMetadata struct {
	ID            bson.ObjectID `bson:"_id,omitempty" json:"id"`
	DestinationID uint          `bson:"destination_id" json:"destination_id"`
	Source        string        `bson:"source" json:"source"`
	ExternalID    string        `bson:"external_id,omitempty" json:"external_id,omitempty"`
	Province      string        `bson:"province,omitempty" json:"province,omitempty"`
	Subcategory   string        `bson:"subcategory,omitempty" json:"subcategory,omitempty"`
	Phone         string        `bson:"phone,omitempty" json:"phone,omitempty"`
	Website       string        `bson:"website,omitempty" json:"website,omitempty"`
	GoogleMapsURL string        `bson:"google_maps_url,omitempty" json:"google_maps_url,omitempty"`
	PriceLevel    int           `bson:"price_level,omitempty" json:"price_level,omitempty"`
	Facilities    []string      `bson:"facilities,omitempty" json:"facilities,omitempty"`
	Tags          []string      `bson:"tags,omitempty" json:"tags,omitempty"`
	RawPayload    bson.M        `bson:"raw_payload,omitempty" json:"raw_payload,omitempty"`
	SyncedAt      time.Time     `bson:"synced_at" json:"synced_at"`
}

// DestinationOffering stores category-specific offerings in PostgreSQL:
// - Restoran/Cafe/Kuliner: menu makanan & minuman (menu_item)
// - Hotel/Penginapan: level/tipe kamar (room_tier)
// - Tempat Hiburan/Wisata: level tiket, wahana, atau paket (ticket_tier, package, facility)
type DestinationOffering struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	DestinationID uint      `gorm:"index;not null" json:"destination_id"`
	OfferingType  string    `gorm:"size:30;index;not null" json:"offering_type"`
	CategoryGroup string    `gorm:"size:80;index" json:"category_group"`
	Name          string    `gorm:"size:160;not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	Price         float64   `gorm:"not null;default:0" json:"price"`
	PriceUnit     string    `gorm:"size:40;default:IDR" json:"price_unit"`
	ImageURL      string    `gorm:"size:500" json:"image_url,omitempty"`
	IsAvailable   bool      `gorm:"default:true;index" json:"is_available"`
	Attributes    JSONMap   `gorm:"type:text" json:"attributes,omitempty"`
	SortOrder     int       `gorm:"default:0" json:"sort_order"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// Geofence defines a circular or polygonal geographic boundary for location monitoring.
type Geofence struct {
	ID            uint          `gorm:"primaryKey" json:"id"`
	DestinationID *uint         `gorm:"index" json:"destination_id,omitempty"`
	Destination   *Destination  `gorm:"foreignKey:DestinationID" json:"destination,omitempty"`
	Name          string        `gorm:"size:160;not null" json:"name"`
	FenceType     string        `gorm:"size:20;not null;default:circle" json:"fence_type"` // circle | polygon
	ZoneCategory  string        `gorm:"size:50;default:destination_area;index" json:"zone_category"`
	CenterLat     float64       `gorm:"not null" json:"center_lat"`
	CenterLng     float64       `gorm:"not null" json:"center_lng"`
	RadiusMeters  float64       `gorm:"default:0" json:"radius_meters"`
	PolygonCoords GeoPointSlice `gorm:"type:text" json:"polygon_coords,omitempty"`
	IsActive      bool          `gorm:"default:true;index" json:"is_active"`
	NotifyOnEnter bool          `gorm:"default:true" json:"notify_on_enter"`
	NotifyMessage string        `gorm:"size:255" json:"notify_message,omitempty"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
}

// GeofenceEvent logs when a user enters, dwells in, or exits a geofence.
type GeofenceEvent struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         *uint     `gorm:"index" json:"user_id,omitempty"`
	GeofenceID     uint      `gorm:"index;not null" json:"geofence_id"`
	Geofence       Geofence  `gorm:"foreignKey:GeofenceID" json:"geofence"`
	EventType      string    `gorm:"size:20;not null" json:"event_type"` // enter | exit | dwell
	Latitude       float64   `gorm:"not null" json:"latitude"`
	Longitude      float64   `gorm:"not null" json:"longitude"`
	DistanceMeters float64   `json:"distance_meters"`
	RecordedAt     time.Time `gorm:"index" json:"recorded_at"`
}
