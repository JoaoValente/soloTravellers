package routes

import (
	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/gateway-service/api/controllers"
	"solo-travellers-backend/shared/rabbitmq"
)

func SetupRoutes(r *gin.Engine, rabbitClient *rabbitmq.RabbitMQClient) {
	// Initialize controllers
	userController := controllers.NewUserController(rabbitClient)
	tripController := controllers.NewTripController(rabbitClient)
	bookingController := controllers.NewBookingController(rabbitClient)
	aiController := controllers.NewAIController(rabbitClient)

	api := r.Group("/api/v1")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)
			users.GET("/profile", userController.GetProfile)
			users.PUT("/profile", userController.UpdateProfile)
			users.DELETE("/profile", userController.DeleteProfile)
		}

		// Trip routes
		trips := api.Group("/trips")
		{
			trips.POST("/", tripController.CreateTrip)
			trips.GET("/", tripController.GetTrips)
			trips.GET("/:id", tripController.GetTrip)
			trips.PUT("/:id", tripController.UpdateTrip)
			trips.DELETE("/:id", tripController.DeleteTrip)
			trips.POST("/:id/itinerary", tripController.AddItineraryItem)
			trips.DELETE("/:id/itinerary/:itemId", tripController.RemoveItineraryItem)
		}

		// Booking routes
		bookings := api.Group("/bookings")
		{
			bookings.POST("/hotels", bookingController.BookHotel)
			bookings.POST("/restaurants", bookingController.BookRestaurant)
			bookings.GET("/", bookingController.GetBookings)
			bookings.GET("/:id", bookingController.GetBooking)
			bookings.DELETE("/:id", bookingController.CancelBooking)
		}

		// AI routes
		ai := api.Group("/ai")
		{
			ai.POST("/chat", aiController.Chat)
			ai.POST("/generate-itinerary", aiController.GenerateItinerary)
			ai.POST("/get-recommendations", aiController.GetRecommendations)
			ai.POST("/get-route-info", aiController.GetRouteInfo)
		}

		// Discovery routes
		discovery := api.Group("/discover")
		{
			discovery.GET("/destinations", tripController.GetDestinations)
			discovery.GET("/places/:city", tripController.GetPlacesByCity)
			discovery.POST("/search", tripController.SearchDestinations)
		}

		// Map routes (proxy to map service)
		maps := api.Group("/map")
		{
			maps.GET("/config", func(c *gin.Context) {
				// Proxy to map service
				c.JSON(200, gin.H{
					"success": true,
					"data": gin.H{
						"defaultTileServer": gin.H{
							"name":        "OpenStreetMap",
							"url":         "https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png",
							"attribution": "© OpenStreetMap contributors",
							"maxZoom":     19,
							"minZoom":     1,
						},
						"defaultCenter": gin.H{
							"latitude":  20.0,
							"longitude": 0.0,
						},
						"defaultZoom": 2,
					},
				})
			})
			maps.GET("/geocode", func(c *gin.Context) {
				// This would proxy to map service
				// For now, return mock data
				c.JSON(200, gin.H{
					"success": true,
					"data": []gin.H{
						{
							"displayName": "Paris, France",
							"latitude":    48.8566,
							"longitude":   2.3522,
							"type":        "city",
							"importance":  1.0,
						},
					},
				})
			})
			maps.GET("/trips/:tripId", func(c *gin.Context) {
				// This would proxy to map service
				// For now, return mock trip map data
				c.JSON(200, gin.H{
					"success": true,
					"data": gin.H{
						"tripId":   c.Param("tripId"),
						"tripName": "Sample Trip",
						"markers": []gin.H{
							{
								"id":    "marker_1",
								"title": "Paris",
								"location": gin.H{
									"latitude":  48.8566,
									"longitude": 2.3522,
								},
								"type":   "trip",
								"status": "planned",
								"color":  "#007bff",
							},
						},
						"routes": []gin.H{},
					},
				})
			})
			maps.GET("/overview", func(c *gin.Context) {
				// This would proxy to map service
				// For now, return mock overview data
				c.JSON(200, gin.H{
					"success": true,
					"data": gin.H{
						"userId": c.GetHeader("X-User-ID"),
						"overview": gin.H{
							"center": gin.H{
								"latitude":  48.8566,
								"longitude": 2.3522,
							},
							"zoom": 5,
							"markers": []gin.H{
								{
									"id":    "marker_paris",
									"title": "Paris",
									"location": gin.H{
										"latitude":  48.8566,
										"longitude": 2.3522,
									},
									"type":   "trip",
									"status": "completed",
									"color":  "#28a745",
								},
								{
									"id":    "marker_tokyo",
									"title": "Tokyo",
									"location": gin.H{
										"latitude":  35.6762,
										"longitude": 139.6503,
									},
									"type":   "trip",
									"status": "upcoming",
									"color":  "#007bff",
								},
								{
									"id":    "marker_nyc",
									"title": "New York",
									"location": gin.H{
										"latitude":  40.7128,
										"longitude": -74.0060,
									},
									"type":   "trip",
									"status": "planning",
									"color":  "#ffc107",
								},
							},
							"routes": []gin.H{
								{
									"id":    "route_1",
									"name":  "Paris to Tokyo",
									"startPoint": gin.H{
										"latitude":  48.8566,
										"longitude": 2.3522,
									},
									"endPoint": gin.H{
										"latitude":  35.6762,
										"longitude": 139.6503,
									},
									"color":  "#007bff",
									"weight": 3,
								},
								{
									"id":    "route_2",
									"name":  "Tokyo to New York",
									"startPoint": gin.H{
										"latitude":  35.6762,
										"longitude": 139.6503,
									},
									"endPoint": gin.H{
										"latitude":  40.7128,
										"longitude": -74.0060,
									},
									"color":  "#ffc107",
									"weight": 3,
								},
							},
						},
					},
				})
			})
		}
	}
}
