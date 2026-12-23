package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "jalanyuu-geo-service/docs"
	"jalanyuu-geo-service/internal/handlers"
	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/database"
	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
)

// @title           JalanYuuu Geo Service API
// @version         1.0
// @description     Layanan Geocoding (Forward & Reverse via Google/Nominatim) dan Geofencing (Circle & Polygon check, event tracking, dan manajemen zona).
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization
// @description     Masukkan JWT dengan format: Bearer <token>
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load failed: %v", err)
	}

	pgDB, err := database.ConnectPostgres(cfg)
	if err != nil {
		log.Fatalf("postgres connection failed: %v", err)
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "jalanyuu-geo-service"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	geoH := &handlers.GeoHandler{DB: pgDB, Cfg: cfg}

	v1 := r.Group("/api/v1")
	{
		// Public Geocoding & Geofencing Read/Check
		v1.GET("/geo/geocode", geoH.ForwardGeocode)
		v1.GET("/geo/reverse", geoH.ReverseGeocode)
		v1.GET("/geofences", geoH.ListGeofences)
		v1.GET("/geofences/:id", geoH.GetGeofence)
		v1.POST("/geofences/check", middleware.OptionalAuth(cfg.JWTSecret), geoH.CheckGeofence)

		// Authenticated User Geofence Events
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.GET("/geofences/events/me", geoH.ListMyGeofenceEvents)
		}

		// Owner / Admin Geofence Management
		ownerGroup := v1.Group("/owner")
		ownerGroup.Use(middleware.JWTAuth(cfg.JWTSecret), middleware.RequireRole(models.RoleOwner, models.RoleAdmin))
		{
			ownerGroup.POST("/geofences", geoH.CreateGeofence)
			ownerGroup.PUT("/geofences/:id", geoH.UpdateGeofence)
			ownerGroup.DELETE("/geofences/:id", geoH.DeleteGeofence)
		}
	}

	log.Printf("jalanyuu-geo-service running on :%s (Swagger: http://localhost:%s/swagger/index.html)", cfg.AppPort, cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
