package ingestor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"jalanyuu-be/internal/models"
)

// InjectDualDB writes places to PostgreSQL (categories, destinations, reviews) and MongoDB (destination_photos, destination_metadata, activity_logs) idempotently.
func InjectDualDB(ctx context.Context, pgDB *gorm.DB, mongoDB *mongo.Database, places []PlaceInput, sourceLabel string) (*IngestStats, error) {
	if pgDB == nil {
		return nil, fmt.Errorf("postgres db is nil")
	}

	stats := &IngestStats{
		CategoryBreakdown: make(map[string]int),
	}

	catMap, err := loadOrCreateCategories(pgDB)
	if err != nil {
		return nil, fmt.Errorf("load categories: %w", err)
	}

	uploader, reviewers, err := ensureSeedUsers(pgDB)
	if err != nil {
		return nil, fmt.Errorf("ensure seed users: %w", err)
	}

	now := time.Now()
	for idx, p := range places {
		slug := strings.ToLower(strings.TrimSpace(p.CategorySlug))
		catID, ok := catMap[slug]
		if !ok {
			catID = catMap["alam"]
			slug = "alam"
		}

		condTime := now
		var existing []models.Destination
		if err := pgDB.Where("LOWER(name) = ? AND LOWER(city) = ?", strings.ToLower(strings.TrimSpace(p.Name)), strings.ToLower(strings.TrimSpace(p.City))).
			Limit(1).Find(&existing).Error; err != nil {
			return nil, fmt.Errorf("query destination %q: %w", p.Name, err)
		}

		var dest models.Destination
		if len(existing) == 0 {
			dest = models.Destination{
				CategoryID:         catID,
				Name:               strings.TrimSpace(p.Name),
				Description:        strings.TrimSpace(p.Description),
				Address:            strings.TrimSpace(p.Address),
				City:               strings.TrimSpace(p.City),
				Latitude:           p.Latitude,
				Longitude:          p.Longitude,
				TicketPrice:        strings.TrimSpace(p.TicketPrice),
				OperationalHours:   strings.TrimSpace(p.OperationalHours),
				IsOpen:             p.IsOpen,
				CurrentCondition:   strings.TrimSpace(p.CurrentCondition),
				ConditionUpdatedAt: &condTime,
				AvgRating:          p.AvgRating,
				ReviewCount:        p.ReviewCount,
				Status:             models.StatusApproved,
			}
			if err := pgDB.Create(&dest).Error; err != nil {
				return nil, fmt.Errorf("create destination %q: %w", p.Name, err)
			}
			stats.PGDestinationsCreated++
		} else {
			dest = existing[0]
			updates := map[string]interface{}{
				"category_id":          catID,
				"description":          strings.TrimSpace(p.Description),
				"address":              strings.TrimSpace(p.Address),
				"latitude":             p.Latitude,
				"longitude":            p.Longitude,
				"ticket_price":         strings.TrimSpace(p.TicketPrice),
				"operational_hours":    strings.TrimSpace(p.OperationalHours),
				"is_open":              p.IsOpen,
				"current_condition":    strings.TrimSpace(p.CurrentCondition),
				"condition_updated_at": &condTime,
				"avg_rating":           p.AvgRating,
				"review_count":         p.ReviewCount,
				"status":               models.StatusApproved,
			}
			if err := pgDB.Model(&dest).Updates(updates).Error; err != nil {
				return nil, fmt.Errorf("update destination %q: %w", p.Name, err)
			}
			stats.PGDestinationsUpdated++
		}

		// Seed sample reviews in PostgreSQL only if destination currently has 0 reviews
		if len(p.SampleReviews) > 0 && len(reviewers) > 0 {
			var existingReviews int64
			if err := pgDB.Model(&models.Review{}).Where("destination_id = ?", dest.ID).Count(&existingReviews).Error; err == nil && existingReviews == 0 {
				for rIdx, rev := range p.SampleReviews {
					reviewer := reviewers[(idx+rIdx)%len(reviewers)]
					rating := rev.Rating
					if rating < 1 || rating > 5 {
						rating = 5
					}
					row := models.Review{
						UserID:        reviewer.ID,
						DestinationID: dest.ID,
						Rating:        rating,
						Comment:       strings.TrimSpace(rev.Comment),
						Status:        models.StatusActive,
					}
					if err := pgDB.Create(&row).Error; err == nil {
						stats.PGReviewsInserted++
					}
				}
			}
		}

		// Write Gallery Wisata photos & flexible metadata to MongoDB
		if mongoDB != nil {
			photosColl := mongoDB.Collection("destination_photos")
			for _, ph := range p.Photos {
				photoURL := strings.TrimSpace(ph.URL)
				if photoURL == "" {
					continue
				}
				filter := bson.M{
					"destination_id": dest.ID,
					"url":            photoURL,
				}
				update := bson.M{
					"$set": bson.M{
						"destination_id": dest.ID,
						"uploader_id":    uploader.ID,
						"uploader_name":  uploader.Name,
						"uploader_role":  uploader.Role,
						"uploader_level": uploader.Level,
						"url":            photoURL,
						"caption":        strings.TrimSpace(ph.Caption),
						"is_official":    ph.IsOfficial,
						"is_reported":    false,
						"status":         models.StatusActive,
					},
					"$setOnInsert": bson.M{
						"created_at": now,
					},
				}
				if _, err := photosColl.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true)); err != nil {
					return nil, fmt.Errorf("upsert mongo photo for %q: %w", p.Name, err)
				}
				stats.MongoPhotosUpserted++
			}

			metaColl := mongoDB.Collection("destination_metadata")
			metaFilter := bson.M{"destination_id": dest.ID}
			metaSet := bson.M{
				"destination_id":  dest.ID,
				"source":          p.Source,
				"external_id":     p.ExternalID,
				"province":        p.Province,
				"subcategory":     p.Subcategory,
				"phone":           p.Phone,
				"website":         p.Website,
				"google_maps_url": p.GoogleMapsURL,
				"price_level":     p.PriceLevel,
				"facilities":      p.Facilities,
				"tags":            p.Tags,
				"synced_at":       now,
			}
			if p.RawPayload != nil {
				metaSet["raw_payload"] = p.RawPayload
			}
			if _, err := metaColl.UpdateOne(ctx, metaFilter, bson.M{"$set": metaSet}, options.UpdateOne().SetUpsert(true)); err != nil {
				return nil, fmt.Errorf("upsert mongo metadata for %q: %w", p.Name, err)
			}
			stats.MongoMetaUpserted++
		}

		stats.TotalProcessed++
		stats.CategoryBreakdown[slug]++
	}

	// Write audit log to MongoDB activity_logs
	if mongoDB != nil {
		_, _ = mongoDB.Collection("activity_logs").InsertOne(ctx, bson.M{
			"action":      "places_ingest",
			"source":      sourceLabel,
			"stats":       stats,
			"executed_at": now,
		})
	}

	return stats, nil
}

func loadOrCreateCategories(db *gorm.DB) (map[string]uint, error) {
	required := []models.Category{
		{Name: "Alam", Slug: "alam", IconKey: "pin-nature", IconURL: "/assets/icons/alam.svg", Description: "Wisata alam, pegunungan, pantai, dan taman nasional"},
		{Name: "Kuliner", Slug: "kuliner", IconKey: "pin-food", IconURL: "/assets/icons/kuliner.svg", Description: "Restoran, kafe, dan pusat kuliner khas daerah"},
		{Name: "Budaya", Slug: "budaya", IconKey: "pin-culture", IconURL: "/assets/icons/budaya.svg", Description: "Museum, situs sejarah, candi, dan kampung adat"},
		{Name: "Keluarga", Slug: "keluarga", IconKey: "pin-family", IconURL: "/assets/icons/keluarga.svg", Description: "Taman bermain, kebun binatang, dan wisata ramah keluarga"},
		{Name: "Spot Foto", Slug: "spot-foto", IconKey: "pin-camera", IconURL: "/assets/icons/spot-foto.svg", Description: "Lokasi estetik dan pemandangan ikonik"},
		{Name: "Cafe", Slug: "cafe", IconKey: "pin-cafe", IconURL: "/assets/icons/cafe.svg", Description: "Kedai kopi, coffee shop estetik, dan tempat nongkrong"},
		{Name: "Hotel", Slug: "hotel", IconKey: "pin-hotel", IconURL: "/assets/icons/hotel.svg", Description: "Hotel, resort, vila, dan penginapan wisata"},
		{Name: "Restoran", Slug: "restoran", IconKey: "pin-restaurant", IconURL: "/assets/icons/restoran.svg", Description: "Restoran keluarga, fine dining, dan rumah makan legendaris"},
	}

	for _, cat := range required {
		var existing []models.Category
		if err := db.Where("slug = ?", cat.Slug).Limit(1).Find(&existing).Error; err == nil && len(existing) == 0 {
			_ = db.Create(&cat).Error
		}
	}

	var all []models.Category
	if err := db.Find(&all).Error; err != nil {
		return nil, err
	}

	out := make(map[string]uint, len(all))
	for _, c := range all {
		out[strings.ToLower(c.Slug)] = c.ID
	}
	return out, nil
}

func ensureSeedUsers(db *gorm.DB) (models.User, []models.User, error) {
	var uploaders []models.User
	if err := db.Where("role = ?", models.RoleAdmin).Order("id asc").Limit(1).Find(&uploaders).Error; err != nil {
		return models.User{}, nil, err
	}

	var uploader models.User
	if len(uploaders) == 0 {
		hash, err := randomBcryptHash()
		if err != nil {
			return uploader, nil, err
		}
		uploader = models.User{
			Name:         "Kurator JalanYuuu",
			Email:        "kurator@jalanyuu.id",
			PasswordHash: hash,
			Role:         models.RoleAdmin,
			Level:        models.LevelTraveler,
			LevelName:    models.LevelNames[models.LevelTraveler],
		}
		if err := db.Create(&uploader).Error; err != nil {
			return uploader, nil, err
		}
	} else {
		uploader = uploaders[0]
	}

	seedReviewers := []struct {
		Name      string
		Email     string
		Level     int
		LevelName string
	}{
		{Name: "Raka Pratama", Email: "raka.traveler@jalanyuu.id", Level: models.LevelTraveler, LevelName: models.LevelNames[models.LevelTraveler]},
		{Name: "Sinta Dewi", Email: "sinta.guider@jalanyuu.id", Level: models.LevelGuider, LevelName: models.LevelNames[models.LevelGuider]},
		{Name: "Dimas Wijaya", Email: "dimas.reviewer@jalanyuu.id", Level: models.LevelReviewer, LevelName: models.LevelNames[models.LevelReviewer]},
	}

	reviewers := make([]models.User, 0, len(seedReviewers))
	for _, sr := range seedReviewers {
		var existing []models.User
		if err := db.Where("email = ?", sr.Email).Limit(1).Find(&existing).Error; err != nil {
			return uploader, nil, err
		}
		var u models.User
		if len(existing) == 0 {
			hash, err := randomBcryptHash()
			if err != nil {
				return uploader, nil, err
			}
			u = models.User{
				Name:         sr.Name,
				Email:        sr.Email,
				PasswordHash: hash,
				Role:         models.RoleUser,
				Level:        sr.Level,
				LevelName:    sr.LevelName,
			}
			if err := db.Create(&u).Error; err != nil {
				return uploader, nil, err
			}
		} else {
			u = existing[0]
		}
		reviewers = append(reviewers, u)
	}

	return uploader, reviewers, nil
}

func randomBcryptHash() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	secret := hex.EncodeToString(buf)
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
