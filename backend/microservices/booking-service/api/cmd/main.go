package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"solo-travellers-backend/microservices/booking-service/api/controllers"
	"solo-travellers-backend/microservices/booking-service/api/services"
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

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "booking-service"})
	})
	controllers.NewBookingController(services.NewBookingService(db)).RegisterRoutes(r)

	if err := server.Run("booking-service", getEnv("PORT", "8083"), r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
