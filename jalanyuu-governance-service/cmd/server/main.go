package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "jalanyuu-governance-service/docs"
	"jalanyuu-governance-service/internal/handlers"
	"jalanyuu-shared/pkg/config"
	"jalanyuu-shared/pkg/database"
	"jalanyuu-shared/pkg/middleware"
	"jalanyuu-shared/pkg/models"
)

// @title           JalanYuuu Governance & Admin Service API
// @version         1.0
// @description     Layanan pengajuan & verifikasi klaim Owner (UC-11/12), moderasi destinasi & laporan ulasan/foto, serta pengelolaan kategori & ikon (UC-10).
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
		log.Printf("warning: mongodb connection failed (%v); photo moderation will skip MongoDB updates", err)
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
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "jalanyuu-governance-service"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	claimH := &handlers.OwnerClaimHandler{DB: pgDB}
	adminH := &handlers.AdminHandler{DB: pgDB, MongoDB: mongoDB}

	v1 := r.Group("/api/v1")
	{
		// Authenticated User Owner-Claim Submission (UC-11)
		protected := v1.Group("")
		protected.Use(middleware.JWTAuth(cfg.JWTSecret))
		{
			protected.POST("/owner-claims", claimH.SubmitOwnerClaim)
			protected.GET("/owner-claims/me", claimH.ListMyOwnerClaims)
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

	log.Printf("jalanyuu-governance-service running on :%s (Swagger: http://localhost:%s/swagger/index.html)", cfg.AppPort, cfg.AppPort)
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
