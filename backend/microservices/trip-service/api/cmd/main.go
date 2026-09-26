package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"solo-travellers-backend/microservices/trip-service/api/controllers"
	"solo-travellers-backend/microservices/trip-service/api/services"
	"solo-travellers-backend/shared/mongodb"
	"solo-travellers-backend/shared/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	db, err := mongodb.NewMongoDBClient(getEnv("MONGODB_URI", "mongodb://localhost:27017"), getEnv("MONGODB_DATABASE", "solo_travellers"))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer db.Close()

	tripService := services.NewTripService(db)
	discoveryService := services.NewDiscoveryService(db)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := discoveryService.SeedIfEmpty(ctx); err != nil {
		log.Fatalf("Failed to seed destinations: %v", err)
	}

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "trip-service"})
	})
	controllers.NewTripController(tripService).RegisterRoutes(r)
	controllers.NewDiscoveryController(discoveryService).RegisterRoutes(r)

	if err := server.Run("trip-service", getEnv("PORT", "8082"), r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
