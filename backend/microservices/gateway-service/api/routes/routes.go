package routes

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"solo-travellers-backend/microservices/gateway-service/api/config"
	"solo-travellers-backend/microservices/gateway-service/api/geocode"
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

		// Map tiles come straight from OpenStreetMap; the gateway only serves the
		// tile settings and geocodes place names (trip destinations) to coordinates.
		maps := api.Group("/map")
		maps.GET("/config", mapConfig)
		maps.GET("/geocode", requireAuth, geocode.New(cfg.GeocoderURL).Handler)
	}

	return nil
}

func mapConfig(c *gin.Context) {
	c.JSON(200, gin.H{
		"defaultTileServer": gin.H{
			"name":        "OpenStreetMap",
			"url":         "https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png",
			"attribution": "© OpenStreetMap contributors",
			"maxZoom":     19,
			"minZoom":     1,
		},
		"defaultCenter": gin.H{"latitude": 20.0, "longitude": 0.0},
		"defaultZoom":   2,
	})
}
