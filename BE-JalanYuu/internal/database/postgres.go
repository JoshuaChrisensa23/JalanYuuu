package database

import (
	"log"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"jalanyuu-be/internal/config"
	"jalanyuu-be/internal/models"
)

// ConnectPostgres initializes PostgreSQL, runs AutoMigrate, and seeds default categories & admin.
func ConnectPostgres(cfg *config.Config) (*gorm.DB, error) {
	logLevel := logger.Silent
	if cfg.AppEnv == "development" {
		logLevel = logger.Warn
	}

	db, err := gorm.Open(postgres.Open(cfg.PostgresDSN), &gorm.Config{
		Logger: logger.Default.LogMode(logLevel),
	})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Destination{},
		&models.DestinationOffering{},
		&models.Geofence{},
		&models.GeofenceEvent{},
		&models.SavedDestination{},
		&models.Review{},
		&models.Trip{},
		&models.OwnerClaim{},
		&models.Report{},
	); err != nil {
		return nil, err
	}

	seedCategories(db)
	seedAdmin(db, cfg)

	return db, nil
}

func seedCategories(db *gorm.DB) {
	defaults := []models.Category{
		{Name: "Alam", Slug: "alam", IconKey: "pin-nature", IconURL: "/assets/icons/alam.svg", Description: "Wisata alam, pegunungan, pantai, dan taman nasional"},
		{Name: "Kuliner", Slug: "kuliner", IconKey: "pin-food", IconURL: "/assets/icons/kuliner.svg", Description: "Restoran, kafe, dan pusat kuliner khas daerah"},
		{Name: "Budaya", Slug: "budaya", IconKey: "pin-culture", IconURL: "/assets/icons/budaya.svg", Description: "Museum, situs sejarah, candi, dan kampung adat"},
		{Name: "Keluarga", Slug: "keluarga", IconKey: "pin-family", IconURL: "/assets/icons/keluarga.svg", Description: "Taman bermain, kebun binatang, dan wisata ramah keluarga"},
		{Name: "Spot Foto", Slug: "spot-foto", IconKey: "pin-camera", IconURL: "/assets/icons/spot-foto.svg", Description: "Lokasi estetik dan pemandangan ikonik"},
		{Name: "Cafe", Slug: "cafe", IconKey: "pin-cafe", IconURL: "/assets/icons/cafe.svg", Description: "Kedai kopi, coffee shop estetik, dan tempat nongkrong"},
		{Name: "Hotel", Slug: "hotel", IconKey: "pin-hotel", IconURL: "/assets/icons/hotel.svg", Description: "Hotel, resort, vila, dan penginapan wisata"},
		{Name: "Restoran", Slug: "restoran", IconKey: "pin-restaurant", IconURL: "/assets/icons/restoran.svg", Description: "Restoran keluarga, fine dining, dan rumah makan legendaris"},
	}

	for _, cat := range defaults {
		var existing models.Category
		if err := db.Where("slug = ?", cat.Slug).First(&existing).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&cat).Error; err != nil {
				log.Printf("seed category %s warning: %v", cat.Slug, err)
			}
		}
	}
}

func seedAdmin(db *gorm.DB, cfg *config.Config) {
	if cfg.SeedAdminEmail == "" || cfg.SeedAdminPass == "" {
		return
	}

	var existing models.User
	if err := db.Where("email = ?", cfg.SeedAdminEmail).First(&existing).Error; err == gorm.ErrRecordNotFound {
		hash, err := bcrypt.GenerateFromPassword([]byte(cfg.SeedAdminPass), bcrypt.DefaultCost)
		if err != nil {
			log.Printf("seed admin hash warning: %v", err)
			return
		}
		admin := models.User{
			Name:         "Admin JalanYuuu",
			Email:        cfg.SeedAdminEmail,
			PasswordHash: string(hash),
			Role:         models.RoleAdmin,
			Level:        models.LevelTraveler,
			LevelName:    models.LevelNames[models.LevelTraveler],
		}
		if err := db.Create(&admin).Error; err != nil {
			log.Printf("seed admin create warning: %v", err)
		}
	}
}
