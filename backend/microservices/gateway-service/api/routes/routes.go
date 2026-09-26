package routes

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"solo-travellers-backend/microservices/gateway-service/api/config"
	"solo-travellers-backend/microservices/gateway-service/api/proxy"
	"solo-travellers-backend/shared/auth"
)

// SetupRoutes mounts the public API. Requests are authenticated with a JWT and
// then reverse-proxied to the owning service, which receives the caller's ID in
// X-User-ID. Only registration, login and destination discovery are public.
func SetupRoutes(r *gin.Engine, cfg config.Config) error {
	userProxy, err := proxy.New(cfg.UserServiceURL, "")
	if err != nil {
		return fmt.Errorf("user service URL: %w", err)
	}
	tripProxy, err := proxy.New(cfg.TripServiceURL, "")
	if err != nil {
		return fmt.Errorf("trip service URL: %w", err)
	}
	bookingProxy, err := proxy.New(cfg.BookingServiceURL, "")
	if err != nil {
		return fmt.Errorf("booking service URL: %w", err)
	}
	aiProxy, err := proxy.New(cfg.AIServiceURL, "/api/v1/ai")
	if err != nil {
		return fmt.Errorf("AI service URL: %w", err)
	}

	requireAuth := auth.RequireAuth(cfg.JWTSecret)
	public := auth.StripUserID() // a client must never be able to pick its own X-User-ID

	api := r.Group("/api/v1")
	{
		users := api.Group("/users")
		users.POST("/register", public, userProxy)
		users.POST("/login", public, userProxy)
		// Listed explicitly: gin cannot mix a catch-all with the static /register and /login.
		users.GET("/profile", requireAuth, userProxy)
		users.PUT("/profile", requireAuth, userProxy)
		users.DELETE("/profile", requireAuth, userProxy)
		users.PUT("/password", requireAuth, userProxy)
		users.GET("/search", requireAuth, userProxy)

		trips := api.Group("/trips", requireAuth)
		trips.Any("", tripProxy)
		trips.Any("/*path", tripProxy)

		bookings := api.Group("/bookings", requireAuth)
		bookings.Any("", bookingProxy)
		bookings.Any("/*path", bookingProxy)

		api.Group("/ai", requireAuth).Any("/*path", aiProxy)

		api.Group("/discover", public).Any("/*path", tripProxy)

		// Map routes: still mock data until the map service is wired in.
		// Config and geocoding are public; per-user data needs a valid JWT.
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
			maps.GET("/trips/:tripId", requireAuth, func(c *gin.Context) {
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
			maps.GET("/overview", requireAuth, func(c *gin.Context) {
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
									"id":   "route_1",
									"name": "Paris to Tokyo",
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
									"id":   "route_2",
									"name": "Tokyo to New York",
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

	return nil
}
