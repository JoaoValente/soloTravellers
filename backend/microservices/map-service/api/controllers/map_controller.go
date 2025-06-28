package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"map-service/api/models"
	"map-service/api/services"
)

type MapController struct {
	mapService *services.MapService
}

func NewMapController() *MapController {
	return &MapController{
		mapService: services.NewMapService(),
	}
}

// GetMapConfig returns the default map configuration
func (mc *MapController) GetMapConfig(c *gin.Context) {
	config := mc.mapService.GetDefaultMapConfig()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}

// GeocodeLocation geocodes a location string to coordinates
func (mc *MapController) GeocodeLocation(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Query parameter 'q' is required",
		})
		return
	}

	results, err := mc.mapService.GeocodeLocation(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to geocode location: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    results,
	})
}

// GetTripMapData returns map data for a specific trip
func (mc *MapController) GetTripMapData(c *gin.Context) {
	tripID := c.Param("tripId")
	userID := c.GetHeader("X-User-ID")

	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Trip ID is required",
		})
		return
	}

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "User ID is required",
		})
		return
	}

	// For now, return mock data based on trip ID
	// In a real implementation, you'd fetch from database
	mockData := mc.getMockTripMapData(tripID, userID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    mockData,
	})
}

// GetUserMapOverview returns overview map data for all user trips
func (mc *MapController) GetUserMapOverview(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "User ID is required",
		})
		return
	}

	// Get mock trip data
	trips := mc.getMockUserTrips(userID)

	overview, err := mc.mapService.GenerateUserMapOverview(userID, trips)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to generate map overview: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    overview,
	})
}

// CreateTripMap creates a new map for a trip
func (mc *MapController) CreateTripMap(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "User ID is required",
		})
		return
	}

	var request struct {
		TripID       string   `json:"tripId" binding:"required"`
		TripName     string   `json:"tripName" binding:"required"`
		Destinations []string `json:"destinations" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid request: " + err.Error(),
		})
		return
	}

	mapData, err := mc.mapService.GenerateTripMapData(
		request.TripID,
		request.TripName,
		request.Destinations,
		userID,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to create trip map: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    mapData,
	})
}

// UpdateMarker updates a map marker
func (mc *MapController) UpdateMarker(c *gin.Context) {
	markerID := c.Param("markerId")
	userID := c.GetHeader("X-User-ID")

	if markerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Marker ID is required",
		})
		return
	}

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "User ID is required",
		})
		return
	}

	var marker models.MapMarker
	if err := c.ShouldBindJSON(&marker); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid marker data: " + err.Error(),
		})
		return
	}

	// In a real implementation, you'd update the marker in the database
	marker.ID = markerID
	marker.UserID = userID

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    marker,
	})
}

// GetTripMap returns map data for a specific trip
func (mc *MapController) GetTripMap(c *gin.Context) {
	tripID := c.Param("tripId")
	if tripID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Trip ID is required",
		})
		return
	}

	tripData, err := mc.mapService.GetTripMapData(tripID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   "Failed to get trip map data: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    tripData,
	})
}

// Helper methods for mock data

func (mc *MapController) getMockTripMapData(tripID, userID string) *models.TripMapData {
	// Mock data based on trip ID
	switch tripID {
	case "1":
		mapData, _ := mc.mapService.GenerateTripMapData(
			"1",
			"European Adventure",
			[]string{"Paris, France", "Rome, Italy", "Barcelona, Spain"},
			userID,
		)
		return mapData
	case "2":
		mapData, _ := mc.mapService.GenerateTripMapData(
			"2",
			"Asian Explorer",
			[]string{"Tokyo, Japan", "Seoul, South Korea", "Bangkok, Thailand"},
			userID,
		)
		return mapData
	default:
		mapData, _ := mc.mapService.GenerateTripMapData(
			tripID,
			"Sample Trip",
			[]string{"New York, USA", "London, UK"},
			userID,
		)
		return mapData
	}
}

func (mc *MapController) getMockUserTrips(userID string) []models.TripMapData {
	trips := []models.TripMapData{}

	// Add sample trips
	trip1 := mc.getMockTripMapData("1", userID)
	if trip1 != nil {
		trips = append(trips, *trip1)
	}

	trip2 := mc.getMockTripMapData("2", userID)
	if trip2 != nil {
		trips = append(trips, *trip2)
	}

	return trips
}

// GetTileProxy proxies tile requests (optional, for caching or custom tile servers)
func (mc *MapController) GetTileProxy(c *gin.Context) {
	z := c.Param("z")
	x := c.Param("x")
	y := c.Param("y")

	// Validate parameters
	if z == "" || x == "" || y == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid tile coordinates",
		})
		return
	}

	// Validate ranges
	zInt, err := strconv.Atoi(z)
	if err != nil || zInt < 0 || zInt > 19 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"error":   "Invalid zoom level",
		})
		return
	}

	// For now, redirect to OpenStreetMap tiles
	// In a real implementation, you might cache tiles or serve from local storage
	tileURL := "https://a.tile.openstreetmap.org/" + z + "/" + x + "/" + y + ".png"
	c.Redirect(http.StatusFound, tileURL)
}
