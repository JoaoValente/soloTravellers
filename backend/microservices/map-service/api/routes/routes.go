package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/gin-contrib/cors"
	"map-service/api/controllers"
)

func SetupRoutes() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:4200", "http://localhost:3000"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization", "X-User-ID"}
	router.Use(cors.New(config))

	// Initialize controllers
	mapController := controllers.NewMapController()

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Map configuration
		v1.GET("/map/config", mapController.GetMapConfig)

		// Geocoding
		v1.GET("/map/geocode", mapController.GeocodeLocation)

		// Trip maps
		v1.GET("/map/trips/:tripId", mapController.GetTripMap)
		v1.POST("/map/trips", mapController.CreateTripMap)

		// User map overview
		v1.GET("/map/overview", mapController.GetUserMapOverview)

		// Markers
		v1.PUT("/map/markers/:markerId", mapController.UpdateMarker)

		// Tile proxy (optional)
		v1.GET("/map/tiles/:z/:x/:y", mapController.GetTileProxy)
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "map-service",
		})
	})

	return router
}
