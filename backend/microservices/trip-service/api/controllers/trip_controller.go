package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/trip-service/api/models"
	"solo-travellers-backend/microservices/trip-service/api/services"
	"solo-travellers-backend/shared/auth"
	"solo-travellers-backend/shared/validation"
)

type TripController struct {
	tripService *services.TripService
}

func NewTripController(tripService *services.TripService) *TripController {
	return &TripController{tripService: tripService}
}

// RegisterRoutes mounts the trip endpoints under /api/v1/trips. They rely on
// the gateway having set X-User-ID from the caller's JWT.
func (tc *TripController) RegisterRoutes(r *gin.Engine) {
	trips := r.Group("/api/v1/trips")
	trips.POST("", tc.CreateTrip)
	trips.GET("", tc.GetTrips)
	trips.GET("/search", tc.SearchTrips)
	trips.GET("/stats", tc.GetTripStats)
	trips.GET("/:id", tc.GetTrip)
	trips.PUT("/:id", tc.UpdateTrip)
	trips.DELETE("/:id", tc.DeleteTrip)
	trips.POST("/:id/itinerary", tc.AddItineraryItem)
	trips.DELETE("/:id/itinerary/:itemId", tc.RemoveItineraryItem)
}

func (tc *TripController) CreateTrip(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.CreateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	trip, err := tc.tripService.CreateTrip(userID, req)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Trip created successfully",
		"trip":    trip,
	})
}

func (tc *TripController) GetTrips(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	status := c.Query("status")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	trips, err := tc.tripService.GetUserTrips(userID, status, limit, offset)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trips retrieved successfully",
		"trips":   trips,
	})
}

func (tc *TripController) GetTrip(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	trip, err := tc.tripService.GetTripByID(c.Param("id"))
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	if trip.UserID.Hex() != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": services.ErrNotTripOwner.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip retrieved successfully",
		"trip":    trip,
	})
}

func (tc *TripController) UpdateTrip(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.UpdateTripRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	trip, err := tc.tripService.UpdateTrip(c.Param("id"), userID, req)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip updated successfully",
		"trip":    trip,
	})
}

func (tc *TripController) DeleteTrip(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	if err := tc.tripService.DeleteTrip(c.Param("id"), userID); err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trip deleted successfully"})
}

func (tc *TripController) AddItineraryItem(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.AddItineraryItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	trip, err := tc.tripService.AddItineraryItem(c.Param("id"), userID, req)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Itinerary item added successfully",
		"trip":    trip,
	})
}

func (tc *TripController) RemoveItineraryItem(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	trip, err := tc.tripService.RemoveItineraryItem(c.Param("id"), userID, c.Param("itemId"))
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Itinerary item removed successfully",
		"trip":    trip,
	})
}

func (tc *TripController) SearchTrips(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter is required"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	trips, err := tc.tripService.SearchTrips(userID, query, limit)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip search completed",
		"trips":   trips,
	})
}

func (tc *TripController) GetTripStats(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	stats, err := tc.tripService.GetTripStats(userID)
	if err != nil {
		c.JSON(tripStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Trip statistics retrieved successfully",
		"stats":   stats,
	})
}

// tripStatus maps service errors to HTTP status codes.
func tripStatus(err error) int {
	var inputErr *services.InputError
	switch {
	case errors.As(err, &inputErr):
		return http.StatusBadRequest
	case errors.Is(err, services.ErrTripNotFound):
		return http.StatusNotFound
	case errors.Is(err, services.ErrNotTripOwner):
		return http.StatusForbidden
	default:
		return http.StatusInternalServerError
	}
}

// requireUserID returns the user ID set by the gateway, or writes a 401.
func requireUserID(c *gin.Context) (string, bool) {
	userID := c.GetHeader(auth.UserIDHeader)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return "", false
	}
	return userID, true
}
