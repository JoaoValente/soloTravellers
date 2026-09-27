package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"solo-travellers-backend/microservices/user-service/api/controllers"
	"solo-travellers-backend/microservices/user-service/api/services"
	"solo-travellers-backend/shared/mail"
	"solo-travellers-backend/shared/mongodb"
	"solo-travellers-backend/shared/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET must be set")
	}

	db, err := mongodb.NewMongoDBClient(getEnv("MONGODB_URI", "mongodb://localhost:27017"), getEnv("MONGODB_DATABASE", "solo_travellers"))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer db.Close()

	userService := services.NewUserService(db, mail.NewMailerFromEnv())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := userService.EnsureIndexes(ctx); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "user-service"})
	})
	controllers.NewUserController(userService, jwtSecret).RegisterRoutes(r)

	if err := server.Run("user-service", getEnv("PORT", "8081"), r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
