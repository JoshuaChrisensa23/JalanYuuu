package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"jalanyuu-api-gateway/internal/proxy"
)

func main() {
	_ = godotenv.Load()

	port := getEnv("APP_PORT", "8080")
	targets := map[proxy.ServiceKey]string{
		proxy.ServiceAuth:        getEnv("AUTH_SERVICE_URL", "http://localhost:8081"),
		proxy.ServiceDestination: getEnv("DESTINATION_SERVICE_URL", "http://localhost:8082"),
		proxy.ServiceEngagement:  getEnv("ENGAGEMENT_SERVICE_URL", "http://localhost:8083"),
		proxy.ServiceGeo:         getEnv("GEO_SERVICE_URL", "http://localhost:8084"),
		proxy.ServiceGovernance:  getEnv("GOVERNANCE_SERVICE_URL", "http://localhost:8085"),
	}

	dispatcher, err := proxy.NewDispatcher(targets)
	if err != nil {
		log.Fatalf("gateway init failed: %v", err)
	}

	r := gin.Default()
	r.Use(corsMiddleware())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "jalanyuu-api-gateway",
		})
	})

	r.GET("/services", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"gateway": "http://localhost:" + port,
			"services": gin.H{
				"auth":        targets[proxy.ServiceAuth],
				"destination": targets[proxy.ServiceDestination],
				"engagement":  targets[proxy.ServiceEngagement],
				"geo":         targets[proxy.ServiceGeo],
				"governance":  targets[proxy.ServiceGovernance],
			},
		})
	})

	r.Any("/api/v1/*path", dispatcher)

	log.Printf("jalanyuu-api-gateway running on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("gateway stopped: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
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
