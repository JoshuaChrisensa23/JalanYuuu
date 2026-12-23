package services

import (
	"gorm.io/gorm"

	"jalanyuu-be/internal/models"
)

// LevelProgress summarizes a user's current level, stats, and targets for the next level.
type LevelProgress struct {
	CurrentLevel       int    `json:"current_level"`
	CurrentLevelName   string `json:"current_level_name"`
	SavedCount         int64  `json:"saved_count"`
	ReviewCount        int64  `json:"review_count"`
	GuiderTripsCount   int64  `json:"guider_trips_count"`   // completed trips >= 15 km
	TravelerTripsCount int64  `json:"traveler_trips_count"` // completed trips >= 40 km
	NextLevelTarget    string `json:"next_level_target"`
}

// EvaluateLevel determines the highest qualifying level (1..5) based on PRD section 3.2 rules.
func EvaluateLevel(savedCount, reviewCount, guiderTripsCount, travelerTripsCount int64) (int, string) {
	switch {
	case travelerTripsCount >= 15 && reviewCount >= 50:
		return models.LevelTraveler, models.LevelNames[models.LevelTraveler]
	case guiderTripsCount > 20:
		return models.LevelGuider, models.LevelNames[models.LevelGuider]
	case reviewCount >= 30:
		return models.LevelReviewer, models.LevelNames[models.LevelReviewer]
	case savedCount >= 45:
		return models.LevelLooker, models.LevelNames[models.LevelLooker]
	default:
		return models.LevelNewBee, models.LevelNames[models.LevelNewBee]
	}
}

// RecalculateUserLevel queries current user stats, evaluates the highest level, and updates the user record.
func RecalculateUserLevel(db *gorm.DB, userID uint) (*LevelProgress, error) {
	var savedCount, reviewCount, guiderTripsCount, travelerTripsCount int64

	if err := db.Model(&models.SavedDestination{}).
		Where("user_id = ?", userID).
		Count(&savedCount).Error; err != nil {
		return nil, err
	}

	if err := db.Model(&models.Review{}).
		Where("user_id = ? AND status = ?", userID, models.StatusActive).
		Count(&reviewCount).Error; err != nil {
		return nil, err
	}

	if err := db.Model(&models.Trip{}).
		Where("user_id = ? AND status = ? AND distance_km >= ?", userID, models.StatusCompleted, 15.0).
		Count(&guiderTripsCount).Error; err != nil {
		return nil, err
	}

	if err := db.Model(&models.Trip{}).
		Where("user_id = ? AND status = ? AND distance_km >= ?", userID, models.StatusCompleted, 40.0).
		Count(&travelerTripsCount).Error; err != nil {
		return nil, err
	}

	level, levelName := EvaluateLevel(savedCount, reviewCount, guiderTripsCount, travelerTripsCount)

	if err := db.Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"level":      level,
			"level_name": levelName,
		}).Error; err != nil {
		return nil, err
	}

	return &LevelProgress{
		CurrentLevel:       level,
		CurrentLevelName:   levelName,
		SavedCount:         savedCount,
		ReviewCount:        reviewCount,
		GuiderTripsCount:   guiderTripsCount,
		TravelerTripsCount: travelerTripsCount,
		NextLevelTarget:    nextTargetDescription(level),
	}, nil
}

func nextTargetDescription(level int) string {
	switch level {
	case models.LevelNewBee:
		return "Simpan 45+ destinasi untuk mencapai Looker, atau tulis 30+ ulasan untuk Reviewer"
	case models.LevelLooker:
		return "Tulis 30+ ulasan destinasi untuk mencapai level Reviewer"
	case models.LevelReviewer:
		return "Selesaikan >20 perjalanan (minimal 15 km/perjalanan) untuk mencapai level Guider"
	case models.LevelGuider:
		return "Selesaikan minimal 15 perjalanan (+40 km) dan 50 ulasan untuk mencapai level Traveler"
	default:
		return "Anda telah mencapai level tertinggi (Traveler)"
	}
}
