package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "jalanyuu-be/docs"
	"jalanyuu-be/internal/config"
	"jalanyuu-be/internal/database"
	"jalanyuu-be/internal/handlers"
	"jalanyuu-be/internal/middleware"
	"jalanyuu-be/internal/models"
)

// @title           JalanYuuu API
// @version         1.0
// @description     Backend API untuk aplikasi pariwisata berbasis peta interaktif JalanYuuu (Explore Anywhere, Easily).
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

	mongoClient, mongoDB, err := database.ConnectMongo(cfg)
	if err != nil {
		log.Printf("warning: mongodb connection failed (%v); gallery endpoints will return 503 until MongoDB is reachable", err)
	} else {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = mongoClient.Disconnect(ctx)
		}()
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "jalanyuu-be",
		})
	})

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	authH := &handlers.AuthHandler{DB: pgDB, Cfg: cfg}
	destH := &handlers.DestinationHandler{DB: pgDB, MongoDB: mongoDB}
	actH := &handlers.UserActivityHandler{DB: pgDB, MongoDB: mongoDB}
	ownerH := &handlers.OwnerHandler{DB: pgDB}
	adminH := &handlers.AdminHandler{DB: pgDB, MongoDB: mongoDB}
	offeringH := &handlers.OfferingHandler{DB: pgDB}
	geoH := &handlers.GeoHandler{DB: pgDB, Cfg: cfg}

	v1 := r.Group("/api/v1")
	{
		// Public Auth
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}

		// Public / Guest Exploration
		v1.GET("/categories", destH.ListCategories)
		v1.GET("/categories/:slug/offering-schema", offeringH.GetCategoryOfferingSchema)
		v1.GET("/maps/nearby", destH.GetLiveMaps)
		v1.GET("/destinations", destH.SearchDestinations)
		v1.GET("/destinations/top-rating", destH.GetTop5Rating)
		v1.GET("/destinations/recommendations", middleware.OptionalAuth(cfg.JWTSecret), destH.GetTop10Recommendations)
		v1.GET("/destinations/:id", destH.GetDestinationDetail)
		v1.GET("/destinations/:id/gallery", actH.GetDestinationGallery)
		v1.GET("/destinations/:id/offerings", offeringH.ListDestinationOfferings)

		// Geocoding & Geofencing Read/Check
		v1.GET("/geo/geocode", geoH.ForwardGeocode)
		v1.GET("/geo/reverse", geoH.ReverseGeocode)
		v1.GET("/geofences", geoH.ListGeofences)
		v1.GET("/geofences/:id", geoH.GetGeofence)
		v1.POST("/geofences/check", middleware.OptionalAuth(cfg.JWTSecret), geoH.CheckGeofence)

		// Authenticated User Routes (User, Owner, Admin)
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.GET("/auth/me", authH.GetProfile)
			protected.PUT("/auth/preferences", authH.UpdatePreferences)

			// Saved Destinations (UC-06)
			protected.POST("/saved-destinations", actH.SaveDestination)
			protected.GET("/saved-destinations", actH.ListSavedDestinations)
			protected.DELETE("/saved-destinations/:destinationId", actH.RemoveSavedDestination)

			// Reviews & Gallery (UC-07)
			protected.POST("/destinations/:id/reviews", actH.CreateReview)
			protected.POST("/destinations/:id/gallery", actH.UploadGalleryPhoto)

			// Trips (UC-08)
			protected.POST("/trips/start", actH.StartTrip)
			protected.POST("/trips/:id/complete", actH.CompleteTrip)
			protected.GET("/trips", actH.ListMyTrips)

			// Reports
			protected.POST("/reports", actH.CreateReport)

			// Owner Claim Submission (UC-11)
			protected.POST("/owner-claims", ownerH.SubmitOwnerClaim)
			protected.GET("/owner-claims/me", ownerH.ListMyOwnerClaims)

			// Field condition update (Owner or Guider+)
			protected.PATCH("/destinations/:id/condition", ownerH.UpdateDestinationCondition)

			// Geofence event history
			protected.GET("/geofences/events/me", geoH.ListMyGeofenceEvents)
		}

		// Owner-Only Routes (UC-13)
		ownerGroup := v1.Group("/owner")
		ownerGroup.Use(middleware.JWTAuth(cfg.JWTSecret), middleware.RequireRole(models.RoleOwner, models.RoleAdmin))
		{
			ownerGroup.POST("/destinations", ownerH.CreateOwnerDestination)
			ownerGroup.PUT("/destinations/:id", ownerH.UpdateOwnerDestination)
			ownerGroup.POST("/destinations/:id/offerings", offeringH.CreateOffering)
			ownerGroup.POST("/destinations/:id/offerings/bulk", offeringH.BulkCreateOfferings)
			ownerGroup.PUT("/destinations/:id/offerings/:offeringId", offeringH.UpdateOffering)
			ownerGroup.DELETE("/destinations/:id/offerings/:offeringId", offeringH.DeleteOffering)
			ownerGroup.POST("/geofences", geoH.CreateGeofence)
			ownerGroup.PUT("/geofences/:id", geoH.UpdateGeofence)
			ownerGroup.DELETE("/geofences/:id", geoH.DeleteGeofence)
			ownerGroup.POST("/reviews/:id/reply", ownerH.ReplyReview)
		}

		// Admin-Only Routes (UC-10 & UC-12)
		adminGroup := v1.Group("/admin")
		adminGroup.Use(middleware.JWTAuth(cfg.JWTSecret), middleware.RequireRole(models.RoleAdmin))
		{
			adminGroup.GET("/owner-claims", adminH.ListOwnerClaims)
			adminGroup.PATCH("/owner-claims/:id", adminH.ReviewOwnerClaim)
			adminGroup.PATCH("/destinations/:id/status", adminH.UpdateDestinationStatus)
			adminGroup.GET("/reports", adminH.ListReports)
			adminGroup.PATCH("/reports/:id", adminH.ResolveReport)
			adminGroup.POST("/categories", adminH.CreateCategory)
			adminGroup.PUT("/categories/:id", adminH.UpdateCategory)
			adminGroup.DELETE("/categories/:id", adminH.DeleteCategory)
		}
	}

	log.Printf("JalanYuuu BE running on :%s (Swagger: http://localhost:%s/swagger/index.html)", cfg.AppPort, cfg.AppPort)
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
