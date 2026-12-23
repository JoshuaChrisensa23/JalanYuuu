package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "jalanyuu-engagement-service/docs"
	"jalanyuu-engagement-service/internal/handlers"
	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/database"
	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
)

// @title           JalanYuuu Engagement Service API
// @version         1.0
// @description     Layanan aktivitas pengguna: Simpan Destinasi (Looker+), Ulasan & Balasan Owner, Gallery Wisata (MongoDB), Riwayat Perjalanan (Guider/Traveler), Auto-Leveling (UC-09), dan Laporan.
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
		log.Printf("warning: mongodb connection failed (%v); gallery endpoints will return 503", err)
	} else {
		defer func() {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = mongoClient.Disconnect(ctx)
		}()
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "jalanyuu-engagement-service"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	actH := &handlers.UserActivityHandler{DB: pgDB, MongoDB: mongoDB}
	replyH := &handlers.OwnerReplyHandler{DB: pgDB}

	v1 := r.Group("/api/v1")
	{
		// Public Gallery Read
		v1.GET("/destinations/:id/gallery", actH.GetDestinationGallery)

		// Authenticated User Activity
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.POST("/saved-destinations", actH.SaveDestination)
			protected.GET("/saved-destinations", actH.ListSavedDestinations)
			protected.DELETE("/saved-destinations/:destinationId", actH.RemoveSavedDestination)

			protected.POST("/destinations/:id/reviews", actH.CreateReview)
			protected.POST("/destinations/:id/gallery", actH.UploadGalleryPhoto)

			protected.POST("/trips/start", actH.StartTrip)
			protected.POST("/trips/:id/complete", actH.CompleteTrip)
			protected.GET("/trips", actH.ListMyTrips)

			protected.POST("/reports", actH.CreateReport)
		}

		// Owner Review Reply
		ownerGroup := v1.Group("/owner")
		ownerGroup.Use(middleware.JWTAuth(cfg.JWTSecret), middleware.RequireRole(models.RoleOwner, models.RoleAdmin))
		{
			ownerGroup.POST("/reviews/:id/reply", replyH.ReplyReview)
		}
	}

	log.Printf("jalanyuu-engagement-service running on :%s (Swagger: http://localhost:%s/swagger/index.html)", cfg.AppPort, cfg.AppPort)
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
