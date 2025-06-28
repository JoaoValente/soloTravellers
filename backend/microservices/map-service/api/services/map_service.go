package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"map-service/api/models"
)

type MapService struct {
	geocodingURL string
	userAgent    string
}

func NewMapService() *MapService {
	return &MapService{
		geocodingURL: "https://nominatim.openstreetmap.org",
		userAgent:    "SoloTravellers/1.0",
	}
}

// GetDefaultMapConfig returns the default map configuration
func (s *MapService) GetDefaultMapConfig() models.MapConfig {
	return models.MapConfig{
		DefaultTileServer: models.TileServerConfig{
			Name:        "OpenStreetMap",
			URL:         "https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png",
			Attribution: "© OpenStreetMap contributors",
			MaxZoom:     19,
			MinZoom:     1,
		},
		TileServers: []models.TileServerConfig{
			{
				Name:        "OpenStreetMap",
				URL:         "https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png",
				Attribution: "© OpenStreetMap contributors",
				MaxZoom:     19,
				MinZoom:     1,
			},
			{
				Name:        "OpenTopoMap",
				URL:         "https://{s}.tile.opentopomap.org/{z}/{x}/{y}.png",
				Attribution: "© OpenTopoMap contributors",
				MaxZoom:     17,
				MinZoom:     1,
			},
		},
		DefaultCenter: models.Location{
			Name:      "World Center",
			Latitude:  20.0,
			Longitude: 0.0,
		},
		DefaultZoom: 2,
	}
}

// GeocodeLocation converts a location name to coordinates
func (s *MapService) GeocodeLocation(query string) ([]models.GeocodingResult, error) {
	// Encode the query for URL
	encodedQuery := url.QueryEscape(query)
	
	// Build the request URL
	requestURL := fmt.Sprintf("%s/search?q=%s&format=json&limit=5&addressdetails=1", 
		s.geocodingURL, encodedQuery)

	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: 10 * time.Second,
	}

	// Create request
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Set user agent (required by Nominatim)
	req.Header.Set("User-Agent", s.userAgent)

	// Make request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to make request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoding request failed with status: %d", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %v", err)
	}

	// Parse JSON response
	var nominatimResults []struct {
		DisplayName string    `json:"display_name"`
		Lat         string    `json:"lat"`
		Lon         string    `json:"lon"`
		BoundingBox []string  `json:"boundingbox"`
		Type        string    `json:"type"`
		Importance  float64   `json:"importance"`
	}

	if err := json.Unmarshal(body, &nominatimResults); err != nil {
		return nil, fmt.Errorf("failed to parse JSON response: %v", err)
	}

	// Convert to our format
	results := make([]models.GeocodingResult, len(nominatimResults))
	for i, result := range nominatimResults {
		lat, _ := parseFloat(result.Lat)
		lon, _ := parseFloat(result.Lon)
		
		boundingBox := make([]float64, len(result.BoundingBox))
		for j, bbox := range result.BoundingBox {
			boundingBox[j], _ = parseFloat(bbox)
		}

		results[i] = models.GeocodingResult{
			DisplayName: result.DisplayName,
			Latitude:    lat,
			Longitude:   lon,
			BoundingBox: boundingBox,
			Type:        result.Type,
			Importance:  result.Importance,
		}
	}

	return results, nil
}

// GenerateTripMapData creates map data for a trip
func (s *MapService) GenerateTripMapData(tripID, tripName string, destinations []string, userID string) (*models.TripMapData, error) {
	mapData := &models.TripMapData{
		TripID:   tripID,
		TripName: tripName,
		Markers:  []models.MapMarker{},
		Routes:   []models.MapRoute{},
	}

	var locations []models.Location
	var markers []models.MapMarker
	
	// Geocode each destination and create markers
	for i, dest := range destinations {
		results, err := s.GeocodeLocation(dest)
		if err != nil || len(results) == 0 {
			continue // Skip if geocoding fails
		}

		result := results[0] // Use the first (best) result
		location := models.Location{
			ID:        fmt.Sprintf("loc_%d", i),
			Name:      dest,
			Latitude:  result.Latitude,
			Longitude: result.Longitude,
		}
		locations = append(locations, location)

		// Create marker
		marker := models.MapMarker{
			ID:       fmt.Sprintf("marker_%d", i),
			Location: location,
			Title:    dest,
			Type:     "trip",
			Status:   "planned",
			Color:    s.getStatusColor("planned"),
			UserID:   userID,
			TripID:   tripID,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		markers = append(markers, marker)
	}

	// Create routes between consecutive locations
	var routes []models.MapRoute
	for i := 0; i < len(locations)-1; i++ {
		route := models.MapRoute{
			ID:         fmt.Sprintf("route_%d_%d", i, i+1),
			Name:       fmt.Sprintf("%s to %s", locations[i].Name, locations[i+1].Name),
			StartPoint: locations[i],
			EndPoint:   locations[i+1],
			Color:      "#007bff",
			Weight:     3,
			Type:       "flight",
			UserID:     userID,
			TripID:     tripID,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		routes = append(routes, route)
	}

	// Calculate bounds
	if len(locations) > 0 {
		bounds := s.calculateBounds(locations)
		mapData.Bounds = bounds
		
		// Set center of map view
		centerLat := (bounds.NorthEast.Latitude + bounds.SouthWest.Latitude) / 2
		centerLon := (bounds.NorthEast.Longitude + bounds.SouthWest.Longitude) / 2
		
		mapData.MapView = models.MapView{
			ID:     fmt.Sprintf("view_%s", tripID),
			Name:   fmt.Sprintf("%s Map View", tripName),
			Center: models.Location{
				Latitude:  centerLat,
				Longitude: centerLon,
			},
			Zoom:      s.calculateOptimalZoom(bounds),
			Markers:   markers,
			Routes:    routes,
			UserID:    userID,
			TripID:    tripID,
			IsPublic:  false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
	}

	mapData.Markers = markers
	mapData.Routes = routes

	return mapData, nil
}

// GenerateUserMapOverview creates an overview map for all user trips
func (s *MapService) GenerateUserMapOverview(userID string, trips []models.TripMapData) (*models.UserMapData, error) {
	var allLocations []models.Location
	var allMarkers []models.MapMarker
	var allRoutes []models.MapRoute

	// Collect all locations, markers, and routes from trips
	for _, trip := range trips {
		allMarkers = append(allMarkers, trip.Markers...)
		allRoutes = append(allRoutes, trip.Routes...)
		
		for _, marker := range trip.Markers {
			allLocations = append(allLocations, marker.Location)
		}
	}

	// Calculate overall bounds
	var bounds struct {
		NorthEast models.Location `json:"northEast"`
		SouthWest models.Location `json:"southWest"`
	}
	
	if len(allLocations) > 0 {
		bounds = s.calculateBounds(allLocations)
	}

	// Create overview map view
	centerLat := (bounds.NorthEast.Latitude + bounds.SouthWest.Latitude) / 2
	centerLon := (bounds.NorthEast.Longitude + bounds.SouthWest.Longitude) / 2

	overview := models.MapView{
		ID:     fmt.Sprintf("overview_%s", userID),
		Name:   "My Trips Overview",
		Center: models.Location{
			Latitude:  centerLat,
			Longitude: centerLon,
		},
		Zoom:      s.calculateOptimalZoom(bounds),
		Markers:   allMarkers,
		Routes:    allRoutes,
		UserID:    userID,
		IsPublic:  false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return &models.UserMapData{
		UserID:   userID,
		Trips:    trips,
		Overview: overview,
	}, nil
}

// GetTripMapData returns map data for a specific trip
func (s *MapService) GetTripMapData(tripID string) (*models.TripMapData, error) {
	// Mock data for specific trips
	switch tripID {
	case "trip_paris_2024":
		return s.generateParisTrip()
	case "trip_tokyo_2024":
		return s.generateTokyoTrip()
	case "trip_newyork_2024":
		return s.generateNewYorkTrip()
	default:
		// Generate a default trip or return error
		return s.generateDefaultTrip(tripID)
	}
}

func (s *MapService) generateParisTrip() (*models.TripMapData, error) {
	tripData := &models.TripMapData{
		TripID:   "trip_paris_2024",
		TripName: "Paris Adventure",
		Markers: []models.MapMarker{
			{
				ID: "paris_eiffel",
				Location: models.Location{
					ID:        "eiffel_tower",
					Name:      "Eiffel Tower",
					Latitude:  48.8584,
					Longitude: 2.2945,
				},
				Title:  "Eiffel Tower",
				Type:   "landmark",
				Status: "completed",
				Color:  "#28a745",
				TripID: "trip_paris_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID: "paris_louvre",
				Location: models.Location{
					ID:        "louvre_museum",
					Name:      "Louvre Museum",
					Latitude:  48.8606,
					Longitude: 2.3376,
				},
				Title:  "Louvre Museum",
				Type:   "museum",
				Status: "completed",
				Color:  "#28a745",
				TripID: "trip_paris_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		Routes: []models.MapRoute{
			{
				ID:   "paris_route_1",
				Name: "Eiffel Tower to Louvre",
				StartPoint: models.Location{
					Name:      "Eiffel Tower",
					Latitude:  48.8584,
					Longitude: 2.2945,
				},
				EndPoint: models.Location{
					Name:      "Louvre Museum",
					Latitude:  48.8606,
					Longitude: 2.3376,
				},
				Color:     "#28a745",
				Weight:    3,
				Type:      "walking",
				TripID:    "trip_paris_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
	return tripData, nil
}

func (s *MapService) generateTokyoTrip() (*models.TripMapData, error) {
	tripData := &models.TripMapData{
		TripID:   "trip_tokyo_2024",
		TripName: "Tokyo Explorer",
		Markers: []models.MapMarker{
			{
				ID: "tokyo_shibuya",
				Location: models.Location{
					ID:        "shibuya_crossing",
					Name:      "Shibuya Crossing",
					Latitude:  35.6598,
					Longitude: 139.7006,
				},
				Title:  "Shibuya Crossing",
				Type:   "landmark",
				Status: "planned",
				Color:  "#007bff",
				TripID: "trip_tokyo_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID: "tokyo_senso",
				Location: models.Location{
					ID:        "senso_ji",
					Name:      "Senso-ji Temple",
					Latitude:  35.7148,
					Longitude: 139.7967,
				},
				Title:  "Senso-ji Temple",
				Type:   "temple",
				Status: "planned",
				Color:  "#007bff",
				TripID: "trip_tokyo_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		Routes: []models.MapRoute{
			{
				ID:   "tokyo_route_1",
				Name: "Shibuya to Senso-ji",
				StartPoint: models.Location{
					Name:      "Shibuya Crossing",
					Latitude:  35.6598,
					Longitude: 139.7006,
				},
				EndPoint: models.Location{
					Name:      "Senso-ji Temple",
					Latitude:  35.7148,
					Longitude: 139.7967,
				},
				Color:     "#007bff",
				Weight:    3,
				Type:      "train",
				TripID:    "trip_tokyo_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
	return tripData, nil
}

func (s *MapService) generateNewYorkTrip() (*models.TripMapData, error) {
	tripData := &models.TripMapData{
		TripID:   "trip_newyork_2024",
		TripName: "New York City",
		Markers: []models.MapMarker{
			{
				ID: "nyc_statue",
				Location: models.Location{
					ID:        "statue_liberty",
					Name:      "Statue of Liberty",
					Latitude:  40.6892,
					Longitude: -74.0445,
				},
				Title:  "Statue of Liberty",
				Type:   "landmark",
				Status: "planning",
				Color:  "#ffc107",
				TripID: "trip_newyork_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			{
				ID: "nyc_central_park",
				Location: models.Location{
					ID:        "central_park",
					Name:      "Central Park",
					Latitude:  40.7829,
					Longitude: -73.9654,
				},
				Title:  "Central Park",
				Type:   "park",
				Status: "planning",
				Color:  "#ffc107",
				TripID: "trip_newyork_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
		Routes: []models.MapRoute{
			{
				ID:   "nyc_route_1",
				Name: "Liberty to Central Park",
				StartPoint: models.Location{
					Name:      "Statue of Liberty",
					Latitude:  40.6892,
					Longitude: -74.0445,
				},
				EndPoint: models.Location{
					Name:      "Central Park",
					Latitude:  40.7829,
					Longitude: -73.9654,
				},
				Color:     "#ffc107",
				Weight:    3,
				Type:      "ferry",
				TripID:    "trip_newyork_2024",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
		},
	}
	return tripData, nil
}

func (s *MapService) generateDefaultTrip(tripID string) (*models.TripMapData, error) {
	return &models.TripMapData{
		TripID:   tripID,
		TripName: "Trip",
		Markers:  []models.MapMarker{},
		Routes:   []models.MapRoute{},
	}, nil
}

// Helper functions

func parseFloat(s string) (float64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty string")
	}
	
	var result float64
	_, err := fmt.Sscanf(s, "%f", &result)
	return result, err
}

func (s *MapService) getStatusColor(status string) string {
	switch status {
	case "completed":
		return "#28a745"
	case "active":
		return "#007bff"
	case "planned":
		return "#ffc107"
	case "cancelled":
		return "#dc3545"
	default:
		return "#6c757d"
	}
}

func (s *MapService) calculateBounds(locations []models.Location) struct {
	NorthEast models.Location `json:"northEast"`
	SouthWest models.Location `json:"southWest"`
} {
	if len(locations) == 0 {
		return struct {
			NorthEast models.Location `json:"northEast"`
			SouthWest models.Location `json:"southWest"`
		}{}
	}

	minLat, maxLat := locations[0].Latitude, locations[0].Latitude
	minLon, maxLon := locations[0].Longitude, locations[0].Longitude

	for _, loc := range locations {
		if loc.Latitude < minLat {
			minLat = loc.Latitude
		}
		if loc.Latitude > maxLat {
			maxLat = loc.Latitude
		}
		if loc.Longitude < minLon {
			minLon = loc.Longitude
		}
		if loc.Longitude > maxLon {
			maxLon = loc.Longitude
		}
	}

	// Add some padding
	padding := 0.1
	return struct {
		NorthEast models.Location `json:"northEast"`
		SouthWest models.Location `json:"southWest"`
	}{
		NorthEast: models.Location{Latitude: maxLat + padding, Longitude: maxLon + padding},
		SouthWest: models.Location{Latitude: minLat - padding, Longitude: minLon - padding},
	}
}

func (s *MapService) calculateOptimalZoom(bounds struct {
	NorthEast models.Location `json:"northEast"`
	SouthWest models.Location `json:"southWest"`
}) int {
	latDiff := bounds.NorthEast.Latitude - bounds.SouthWest.Latitude
	lonDiff := bounds.NorthEast.Longitude - bounds.SouthWest.Longitude
	
	maxDiff := latDiff
	if lonDiff > latDiff {
		maxDiff = lonDiff
	}

	// Simple zoom calculation based on bounding box size
	if maxDiff > 90 {
		return 1
	} else if maxDiff > 45 {
		return 2
	} else if maxDiff > 20 {
		return 3
	} else if maxDiff > 10 {
		return 4
	} else if maxDiff > 5 {
		return 5
	} else if maxDiff > 2 {
		return 6
	} else if maxDiff > 1 {
		return 7
	} else if maxDiff > 0.5 {
		return 8
	} else {
		return 10
	}
}
