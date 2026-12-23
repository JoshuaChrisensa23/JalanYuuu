package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppPort          string
	AppEnv           string
	JWTSecret        string
	JWTExpiryHours   int
	PostgresDSN      string
	MongoURI         string
	MongoDB          string
	SeedAdminEmail        string
	SeedAdminPass         string
	GoogleGeocodingAPIKey string
}

// Load reads .env (if present) and environment variables into Config.
func Load() (*Config, error) {
	_ = godotenv.Load()

	expiryHours := 24
	if raw := os.Getenv("JWT_EXPIRY_HOURS"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			expiryHours = parsed
		}
	}

	jwtSecret := getEnv("JWT_SECRET", "")
	if jwtSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET must be set")
	}

	pgHost := getEnv("POSTGRES_HOST", "localhost")
	pgPort := getEnv("POSTGRES_PORT", "5772")
	pgUser := getEnv("POSTGRES_USER", "jalanyuu_admin")
	pgPass := getEnv("POSTGRES_PASSWORD", "")
	pgDB := getEnv("POSTGRES_DB", "jalanyuupgdb")
	pgSSL := getEnv("POSTGRES_SSLMODE", "disable")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=Asia/Jakarta",
		pgHost, pgPort, pgUser, pgPass, pgDB, pgSSL,
	)

	mongoHost := getEnv("MONGO_HOST", "localhost")
	mongoPort := getEnv("MONGO_PORT", "5771")
	mongoUser := getEnv("MONGO_USER", "jalanyuu_admin")
	mongoPass := getEnv("MONGO_PASSWORD", "")
	mongoDB := getEnv("MONGO_DB", "jalanyuumdb")

	var mongoURI string
	if mongoUser != "" && mongoPass != "" {
		mongoURI = fmt.Sprintf("mongodb://%s:%s@%s:%s/?authSource=admin", mongoUser, mongoPass, mongoHost, mongoPort)
	} else {
		mongoURI = fmt.Sprintf("mongodb://%s:%s", mongoHost, mongoPort)
	}

	googleGeoKey := getEnv("GOOGLE_GEOCODING_API_KEY", "")
	if googleGeoKey == "" {
		googleGeoKey = getEnv("GOOGLE_PLACES_API_KEY", getEnv("PLACE_API_KEY_GOOGLE", ""))
	}

	return &Config{
		AppPort:               getEnv("APP_PORT", "8080"),
		AppEnv:                getEnv("APP_ENV", "development"),
		JWTSecret:             jwtSecret,
		JWTExpiryHours:        expiryHours,
		PostgresDSN:           dsn,
		MongoURI:              mongoURI,
		MongoDB:               mongoDB,
		SeedAdminEmail:        getEnv("SEED_ADMIN_EMAIL", ""),
		SeedAdminPass:         getEnv("SEED_ADMIN_PASSWORD", ""),
		GoogleGeocodingAPIKey: googleGeoKey,
	}, nil
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
