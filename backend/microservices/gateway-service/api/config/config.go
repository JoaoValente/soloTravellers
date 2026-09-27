// Package config loads the gateway settings from the environment.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

const minJWTSecretLength = 16

type Config struct {
	Port           string
	JWTSecret      string
	AllowedOrigins []string

	UserServiceURL    string
	TripServiceURL    string
	BookingServiceURL string
	AIServiceURL      string

	// GeocoderURL is a Nominatim server used to turn place names into coordinates.
	GeocoderURL string
}

// Load reads the configuration and fails if JWT_SECRET is missing or too short.
func Load() (Config, error) {
	cfg := Config{
		Port:              getEnv("PORT", "8080"),
		JWTSecret:         os.Getenv("JWT_SECRET"),
		AllowedOrigins:    splitList(getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:4200")),
		UserServiceURL:    getEnv("USER_SERVICE_URL", "http://user-service:8081"),
		TripServiceURL:    getEnv("TRIP_SERVICE_URL", "http://trip-service:8082"),
		BookingServiceURL: getEnv("BOOKING_SERVICE_URL", "http://booking-service:8083"),
		AIServiceURL:      getEnv("AI_SERVICE_URL", "http://ai-service:8084"),
		GeocoderURL:       getEnv("GEOCODER_URL", "https://nominatim.openstreetmap.org"),
	}

	if cfg.JWTSecret == "" {
		return cfg, errors.New("JWT_SECRET must be set")
	}
	if len(cfg.JWTSecret) < minJWTSecretLength {
		return cfg, fmt.Errorf("JWT_SECRET must be at least %d characters", minJWTSecretLength)
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
