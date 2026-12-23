package services

import (
	"math"
	"sort"
	"time"

	"gorm.io/gorm"

	"jalanyuu-be/internal/models"
	"jalanyuu-be/internal/utils"
)

// GeofenceCheckResult represents a single geofence evaluation against a coordinate.
type GeofenceCheckResult struct {
	Geofence       models.Geofence `json:"geofence"`
	IsInside       bool            `json:"is_inside"`
	DistanceMeters float64         `json:"distance_meters"`
}

// GeofenceCheckSummary groups active geofences that contain the point and those nearby.
type GeofenceCheckSummary struct {
	Latitude         float64               `json:"latitude"`
	Longitude        float64               `json:"longitude"`
	InsideGeofences  []GeofenceCheckResult `json:"inside_geofences"`
	NearbyGeofences  []GeofenceCheckResult `json:"nearby_geofences"`
	EventsRecorded   int                   `json:"events_recorded"`
}

// IsPointInCircle checks if (lat, lng) is within radiusMeters of (centerLat, centerLng).
func IsPointInCircle(lat, lng, centerLat, centerLng, radiusMeters float64) (bool, float64) {
	distMeters := math.Round(utils.HaversineKm(lat, lng, centerLat, centerLng)*1000*100) / 100
	return distMeters <= radiusMeters, distMeters
}

// IsPointInPolygon checks whether (lat, lng) lies inside a polygon using the ray-casting algorithm.
func IsPointInPolygon(lat, lng float64, polygon []models.GeoPoint) bool {
	n := len(polygon)
	if n < 3 {
		return false
	}
	inside := false
	j := n - 1
	for i := 0; i < n; i++ {
		yi, xi := polygon[i].Lat, polygon[i].Lng
		yj, xj := polygon[j].Lat, polygon[j].Lng

		intersect := ((yi > lat) != (yj > lat)) &&
			(lng < (xj-xi)*(lat-yi)/(yj-yi)+xi)
		if intersect {
			inside = !inside
		}
		j = i
	}
	return inside
}

// ComputePolygonCentroid calculates the average (lat, lng) center of a polygon.
func ComputePolygonCentroid(polygon []models.GeoPoint) (float64, float64) {
	if len(polygon) == 0 {
		return 0, 0
	}
	var sumLat, sumLng float64
	for _, p := range polygon {
		sumLat += p.Lat
		sumLng += p.Lng
	}
	count := float64(len(polygon))
	return sumLat / count, sumLng / count
}

// EvaluateAndRecordGeofences checks all active geofences against (lat, lng).
// If userID is non-nil, it records an "enter" event for newly entered geofences (debounced per 10 minutes).
func EvaluateAndRecordGeofences(db *gorm.DB, userID *uint, lat, lng, nearbyRadiusMeters float64) (*GeofenceCheckSummary, error) {
	if nearbyRadiusMeters <= 0 {
		nearbyRadiusMeters = 5000 // default 5 km
	}

	var fences []models.Geofence
	if err := db.Preload("Destination.Category").Where("is_active = ?", true).Find(&fences).Error; err != nil {
		return nil, err
	}

	insideList := make([]GeofenceCheckResult, 0)
	nearbyList := make([]GeofenceCheckResult, 0)
	eventsRecorded := 0

	for _, f := range fences {
		var isInside bool
		var distMeters float64

		if f.FenceType == models.FenceTypePolygon && len(f.PolygonCoords) >= 3 {
			isInside = IsPointInPolygon(lat, lng, f.PolygonCoords)
			distMeters = math.Round(utils.HaversineKm(lat, lng, f.CenterLat, f.CenterLng)*1000*100) / 100
		} else {
			isInside, distMeters = IsPointInCircle(lat, lng, f.CenterLat, f.CenterLng, f.RadiusMeters)
		}

		res := GeofenceCheckResult{
			Geofence:       f,
			IsInside:       isInside,
			DistanceMeters: distMeters,
		}

		if isInside {
			insideList = append(insideList, res)
			if userID != nil && recordEnterIfNew(db, *userID, f.ID, lat, lng, distMeters) {
				eventsRecorded++
			}
		} else if distMeters <= nearbyRadiusMeters {
			nearbyList = append(nearbyList, res)
		}
	}

	sort.Slice(insideList, func(i, j int) bool {
		return insideList[i].DistanceMeters < insideList[j].DistanceMeters
	})
	sort.Slice(nearbyList, func(i, j int) bool {
		return nearbyList[i].DistanceMeters < nearbyList[j].DistanceMeters
	})

	return &GeofenceCheckSummary{
		Latitude:        lat,
		Longitude:       lng,
		InsideGeofences: insideList,
		NearbyGeofences: nearbyList,
		EventsRecorded:  eventsRecorded,
	}, nil
}

func recordEnterIfNew(db *gorm.DB, userID, geofenceID uint, lat, lng, distMeters float64) bool {
	var recent models.GeofenceEvent
	cutoff := time.Now().Add(-10 * time.Minute)
	err := db.Where("user_id = ? AND geofence_id = ? AND event_type = ? AND recorded_at >= ?",
		userID, geofenceID, models.GeofenceEventEnter, cutoff).
		First(&recent).Error
	if err == nil {
		// Already recorded recently
		return false
	}

	evt := models.GeofenceEvent{
		UserID:         &userID,
		GeofenceID:     geofenceID,
		EventType:      models.GeofenceEventEnter,
		Latitude:       lat,
		Longitude:      lng,
		DistanceMeters: distMeters,
		RecordedAt:     time.Now(),
	}
	return db.Create(&evt).Error == nil
}
