package services

import (
	"testing"

	"jalanyuu-be/internal/models"
)

func TestEvaluateLevel(t *testing.T) {
	tests := []struct {
		name               string
		savedCount         int64
		reviewCount        int64
		guiderTripsCount   int64
		travelerTripsCount int64
		wantLevel          int
		wantName           string
	}{
		{"NewBee default", 0, 0, 0, 0, models.LevelNewBee, "NewBee"},
		{"NewBee 44 saved", 44, 0, 0, 0, models.LevelNewBee, "NewBee"},
		{"Looker 45 saved", 45, 0, 0, 0, models.LevelLooker, "Looker"},
		{"Reviewer 30 reviews skips Looker", 10, 30, 0, 0, models.LevelReviewer, "Reviewer"},
		{"Guider 21 trips >=15km", 5, 2, 21, 0, models.LevelGuider, "Guider"},
		{"Traveler 15 trips >=40km and 50 reviews", 0, 50, 15, 15, models.LevelTraveler, "Traveler"},
		{"Traveler requires both trips and reviews", 0, 49, 25, 15, models.LevelGuider, "Guider"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotLevel, gotName := EvaluateLevel(tc.savedCount, tc.reviewCount, tc.guiderTripsCount, tc.travelerTripsCount)
			if gotLevel != tc.wantLevel || gotName != tc.wantName {
				t.Fatalf("got (%d, %s), want (%d, %s)", gotLevel, gotName, tc.wantLevel, tc.wantName)
			}
		})
	}
}
