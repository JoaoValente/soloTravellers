package models

import "time"

// Location represents a geographical location
type Location struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Country     string  `json:"country"`
	City        string  `json:"city"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Description string  `json:"description,omitempty"`
}

// MapMarker represents a marker on the map
type MapMarker struct {
	ID          string    `json:"id"`
	Location    Location  `json:"location"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	Type        string    `json:"type"` // trip, hotel, restaurant, attraction
	Status      string    `json:"status"` // planned, active, completed, cancelled
	Icon        string    `json:"icon,omitempty"`
	Color       string    `json:"color,omitempty"`
	UserID      string    `json:"userId"`
	TripID      string    `json:"tripId,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// MapRoute represents a route between locations
type MapRoute struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	StartPoint  Location   `json:"startPoint"`
	EndPoint    Location   `json:"endPoint"`
	Waypoints   []Location `json:"waypoints,omitempty"`
	Color       string     `json:"color"`
	Weight      int        `json:"weight"` // line thickness
	Type        string     `json:"type"` // flight, drive, walk, train
	Distance    float64    `json:"distance,omitempty"` // in kilometers
	Duration    int        `json:"duration,omitempty"` // in minutes
	UserID      string     `json:"userId"`
	TripID      string     `json:"tripId,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

// MapView represents a map view configuration
type MapView struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Center    Location  `json:"center"`
	Zoom      int       `json:"zoom"`
	Markers   []MapMarker `json:"markers"`
	Routes    []MapRoute  `json:"routes"`
	UserID    string    `json:"userId"`
	TripID    string    `json:"tripId,omitempty"`
	IsPublic  bool      `json:"isPublic"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TileServerConfig represents configuration for tile servers
type TileServerConfig struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Attribution string `json:"attribution"`
	MaxZoom     int    `json:"maxZoom"`
	MinZoom     int    `json:"minZoom"`
}

// MapConfig represents the overall map configuration
type MapConfig struct {
	DefaultTileServer TileServerConfig   `json:"defaultTileServer"`
	TileServers       []TileServerConfig `json:"tileServers"`
	DefaultCenter     Location           `json:"defaultCenter"`
	DefaultZoom       int                `json:"defaultZoom"`
	MaxBounds         struct {
		NorthEast Location `json:"northEast"`
		SouthWest Location `json:"southWest"`
	} `json:"maxBounds,omitempty"`
}

// GeocodingResult represents a geocoding search result
type GeocodingResult struct {
	DisplayName string  `json:"displayName"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	BoundingBox []float64 `json:"boundingBox,omitempty"`
	Type        string  `json:"type"`
	Importance  float64 `json:"importance"`
}

// TripMapData represents all map data for a specific trip
type TripMapData struct {
	TripID      string      `json:"tripId"`
	TripName    string      `json:"tripName"`
	MapView     MapView     `json:"mapView"`
	Markers     []MapMarker `json:"markers"`
	Routes      []MapRoute  `json:"routes"`
	Bounds      struct {
		NorthEast Location `json:"northEast"`
		SouthWest Location `json:"southWest"`
	} `json:"bounds"`
}

// UserMapData represents all map data for a user
type UserMapData struct {
	UserID   string        `json:"userId"`
	Trips    []TripMapData `json:"trips"`
	Overview MapView       `json:"overview"`
}
