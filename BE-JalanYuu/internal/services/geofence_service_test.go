package services

import (
	"testing"

	"jalanyuu-be/internal/models"
)

func TestIsPointInCircle(t *testing.T) {
	// Center: Monas Jakarta (-6.1754, 106.8272), radius 500m
	inside, dist := IsPointInCircle(-6.1754, 106.8272, -6.1754, 106.8272, 500)
	if !inside || dist != 0 {
		t.Fatalf("expected center to be inside with 0m, got inside=%v dist=%v", inside, dist)
	}

	// ~1.5km away -> outside 500m
	insideFar, distFar := IsPointInCircle(-6.1900, 106.8272, -6.1754, 106.8272, 500)
	if insideFar || distFar <= 500 {
		t.Fatalf("expected far point outside 500m, got inside=%v dist=%v", insideFar, distFar)
	}
}

func TestIsPointInPolygon(t *testing.T) {
	square := []models.GeoPoint{
		{Lat: -6.20, Lng: 106.80},
		{Lat: -6.20, Lng: 106.85},
		{Lat: -6.25, Lng: 106.85},
		{Lat: -6.25, Lng: 106.80},
	}

	if !IsPointInPolygon(-6.22, 106.82, square) {
		t.Fatalf("expected point (-6.22, 106.82) to be inside square")
	}
	if IsPointInPolygon(-6.18, 106.82, square) {
		t.Fatalf("expected point (-6.18, 106.82) to be outside square")
	}
}

func TestComputePolygonCentroid(t *testing.T) {
	square := []models.GeoPoint{
		{Lat: 0, Lng: 0},
		{Lat: 0, Lng: 10},
		{Lat: 10, Lng: 10},
		{Lat: 10, Lng: 0},
	}
	lat, lng := ComputePolygonCentroid(square)
	if lat != 5 || lng != 5 {
		t.Fatalf("expected centroid (5,5), got (%v,%v)", lat, lng)
	}
}
