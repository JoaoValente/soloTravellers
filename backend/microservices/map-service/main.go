package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"map-service/api/routes"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	// Setup routes
	router := routes.SetupRoutes()

	log.Printf("Map service starting on port %s", port)
	log.Fatal(router.Run(":" + port))
}
