package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "jalanyuu-destination-service/docs"
	"jalanyuu-destination-service/internal/handlers"
	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/database"
	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
)

// @title           JalanYuuu Destination & Offerings Service API
// @version         1.0
// @description     Layanan Live Time Maps, pencarian destinasi, Top 5 Rating, Top 10 Rekomendasi, Detail, serta menu makanan restoran, level kamar hotel, dan level tiket tempat hiburan.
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
		log.Printf("warning: mongodb connection failed (%v); detail gallery/metadata will be empty", err)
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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "jalanyuu-destination-service"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	destH := &handlers.DestinationHandler{DB: pgDB, MongoDB: mongoDB}
	offeringH := &handlers.OfferingHandler{DB: pgDB}
	ownerDestH := &handlers.OwnerDestinationHandler{DB: pgDB}

	v1 := r.Group("/api/v1")
	{
		// Public / Guest Exploration
		v1.GET("/categories", destH.ListCategories)
		v1.GET("/categories/:slug/offering-schema", offeringH.GetCategoryOfferingSchema)
		v1.GET("/maps/nearby", destH.GetLiveMaps)
		v1.GET("/destinations", destH.SearchDestinations)
		v1.GET("/destinations/top-rating", destH.GetTop5Rating)
		v1.GET("/destinations/recommendations", middleware.OptionalAuth(cfg.JWTSecret), destH.GetTop10Recommendations)
		v1.GET("/destinations/:id", destH.GetDestinationDetail)
		v1.GET("/destinations/:id/offerings", offeringH.ListDestinationOfferings)

		// Field condition update (Owner or Guider+)
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.PATCH("/destinations/:id/condition", ownerDestH.UpdateDestinationCondition)
		}

		// Owner-Only Destination & Offerings CRUD
		ownerGroup := v1.Group("/owner")
		ownerGroup.Use(middleware.JWTAuth(cfg.JWTSecret), middleware.RequireRole(models.RoleOwner, models.RoleAdmin))
		{
			ownerGroup.POST("/destinations", ownerDestH.CreateOwnerDestination)
			ownerGroup.PUT("/destinations/:id", ownerDestH.UpdateOwnerDestination)
			ownerGroup.POST("/destinations/:id/offerings", offeringH.CreateOffering)
			ownerGroup.POST("/destinations/:id/offerings/bulk", offeringH.BulkCreateOfferings)
			ownerGroup.PUT("/destinations/:id/offerings/:offeringId", offeringH.UpdateOffering)
			ownerGroup.DELETE("/destinations/:id/offerings/:offeringId", offeringH.DeleteOffering)
		}
	}

	log.Printf("jalanyuu-destination-service running on :%s (Swagger: http://localhost:%s/swagger/index.html)", cfg.AppPort, cfg.AppPort)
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
