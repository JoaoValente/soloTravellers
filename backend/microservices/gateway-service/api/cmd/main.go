package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"solo-travellers-backend/microservices/gateway-service/api/config"
	"solo-travellers-backend/microservices/gateway-service/api/routes"
	"solo-travellers-backend/shared/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()
	r.Use(cors.New(cors.Config{
		AllowOrigins: cfg.AllowedOrigins,
		AllowMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Content-Type", "Authorization"},
		MaxAge:       12 * time.Hour,
	}))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "gateway-service"})
	})

	if err := routes.SetupRoutes(r, cfg); err != nil {
		log.Fatalf("Failed to set up routes: %v", err)
	}

	if err := server.Run("gateway-service", cfg.Port, r); err != nil {
		log.Fatal(err)
	}
}
