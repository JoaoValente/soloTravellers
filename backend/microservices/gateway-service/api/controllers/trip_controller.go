package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/gateway-service/api/models"
	"solo-travellers-backend/shared/rabbitmq"
)

type TripController struct {
	rabbitClient *rabbitmq.RabbitMQClient
}

func NewTripController(rabbitClient *rabbitmq.RabbitMQClient) *TripController {
	return &TripController{
		rabbitClient: rabbitClient,
	}
}

func (tc *TripController) CreateTrip(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var trip models.Trip
	if err := c.ShouldBindJSON(&trip); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	trip.CreatedAt = time.Now()
	trip.UpdatedAt = time.Now()
	trip.Status = "planning"

	message := rabbitmq.Message{
		Type:    "trip_create",
		Payload: trip,
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create trip"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Trip creation initiated",
		"trip_id": trip.ID,
	})
}

func (tc *TripController) GetTrips(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type:    "trip_get_all",
		Payload: map[string]string{"user_id": userID},
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trips"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trips request sent"})
}

func (tc *TripController) GetTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type: "trip_get",
		Payload: map[string]string{
			"trip_id": tripID,
			"user_id": userID,
		},
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trip request sent"})
}

func (tc *TripController) UpdateTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updateData["trip_id"] = tripID
	updateData["user_id"] = userID
	updateData["updated_at"] = time.Now()

	message := rabbitmq.Message{
		Type:    "trip_update",
		Payload: updateData,
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update trip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trip update initiated"})
}

func (tc *TripController) DeleteTrip(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type: "trip_delete",
		Payload: map[string]string{
			"trip_id": tripID,
			"user_id": userID,
		},
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete trip"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Trip deletion initiated"})
}

func (tc *TripController) AddItineraryItem(c *gin.Context) {
	tripID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var item models.ItineraryItem
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	payload := map[string]interface{}{
		"trip_id": tripID,
		"user_id": userID,
		"item":    item,
	}

	message := rabbitmq.Message{
		Type:    "trip_add_itinerary_item",
		Payload: payload,
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add itinerary item"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "Itinerary item addition initiated"})
}

func (tc *TripController) RemoveItineraryItem(c *gin.Context) {
	tripID := c.Param("id")
	itemID := c.Param("itemId")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	payload := map[string]string{
		"trip_id": tripID,
		"item_id": itemID,
		"user_id": userID,
	}

	message := rabbitmq.Message{
		Type:    "trip_remove_itinerary_item",
		Payload: payload,
	}

	if err := tc.rabbitClient.PublishMessage("trip_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove itinerary item"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Itinerary item removal initiated"})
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
