package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/trip-service/api/models"
	"solo-travellers-backend/microservices/trip-service/api/services"
	"solo-travellers-backend/shared/rabbitmq"
)

type TripController struct {
	tripService  *services.TripService
	rabbitClient *rabbitmq.RabbitMQClient
}

func NewTripController(tripService *services.TripService, rabbitClient *rabbitmq.RabbitMQClient) *TripController {
	return &TripController{
		tripService:  tripService,
		rabbitClient: rabbitClient,
	}
}

func (tc *TripController) CreateTrip(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var req models.CreateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Create trip using service
	trip, err := tc.tripService.CreateTrip(userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Trip created successfully",
		"trip":    trip,
	})
}

func (tc *TripController) GetTrips(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	// Get query parameters
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	// Get trips using service
	trips, err := tc.tripService.GetUserTrips(userID, status, limit, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trips retrieved successfully",
		"trips":   trips,
	})
}

func (tc *TripController) GetTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	// Get trip using service
	trip, err := tc.tripService.GetTripByID(tripID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	// Verify ownership
	if trip.UserID.Hex() != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Unauthorized to access this trip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip retrieved successfully",
		"trip":    trip,
	})
}

func (tc *TripController) UpdateTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var req models.UpdateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Update trip using service
	trip, err := tc.tripService.UpdateTrip(tripID, userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip updated successfully",
		"trip":    trip,
	})
}

func (tc *TripController) DeleteTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	// Delete trip using service
	err := tc.tripService.DeleteTrip(tripID, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trip deleted successfully"})
}

func (tc *TripController) AddItineraryItem(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var req models.AddItineraryItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Add itinerary item using service
	trip, err := tc.tripService.AddItineraryItem(tripID, userID, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Itinerary item added successfully",
		"trip":    trip,
	})
}

func (tc *TripController) RemoveItineraryItem(c *gin.Context) {
	tripID := c.Param("id")
	itemID := c.Param("itemId")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	// Remove itinerary item using service
	trip, err := tc.tripService.RemoveItineraryItem(tripID, userID, itemID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Itinerary item removed successfully",
		"trip":    trip,
	})
}

func (tc *TripController) GetDestinations(c *gin.Context) {
	message := rabbitmq.Message{
		Type:    "trip_get_destinations",
		Payload: map[string]interface{}{},
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get destinations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Destinations request sent"})
}

func (tc *TripController) GetPlacesByCity(c *gin.Context) {
	city := c.Param("city")
	
	message := rabbitmq.Message{
		Type:    "trip_get_places_by_city",
		Payload: map[string]string{"city": city},
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get places"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Places request sent"})
}

func (tc *TripController) SearchDestinations(c *gin.Context) {
	var searchRequest struct {
		Query      string   `json:"query"`
		Categories []string `json:"categories"`
		Budget     string   `json:"budget"`
		Continent  string   `json:"continent"`
	}

	if err := c.ShouldBindJSON(&searchRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "trip_search_destinations",
		Payload: searchRequest,
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to search destinations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Search request sent"})
}

func (tc *TripController) SearchTrips(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter is required"})
		return
	}

	limitStr := c.DefaultQuery("limit", "10")
	limit, _ := strconv.Atoi(limitStr)

	// Search trips using service
	trips, err := tc.tripService.SearchTrips(userID, query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip search completed",
		"trips":   trips,
	})
}

func (tc *TripController) GetTripStats(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	// Get trip statistics using service
	stats, err := tc.tripService.GetTripStats(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip statistics retrieved successfully",
		"stats":   stats,
	})
}
