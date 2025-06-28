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
	var request models.TripPlanRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Mock trip creation - in production this would save to database via trip service
	tripID := "trip-" + time.Now().Format("20060102150405")
	
	response := gin.H{
		"id":           tripID,
		"title":        request.Destination + " Trip",
		"destination":  request.Destination,
		"start_date":   request.StartDate,
		"end_date":     request.EndDate,
		"budget":       request.BudgetAmount,
		"currency":     request.BudgetCurrency,
		"interests":    request.Interests,
		"routes":       len(request.Routes),
		"accommodations": len(request.Accommodations),
		"restaurants":  len(request.Restaurants),
		"activities":   len(request.Activities),
		"status":       "planning",
		"created_at":   time.Now(),
		"message":      "Trip created successfully",
	}

	c.JSON(http.StatusCreated, response)
}

func (tc *TripController) GetTrips(c *gin.Context) {
	mockTrips := []gin.H{
		{
			"id": "1",
			"title": "Paris Adventure",
			"destination": "Paris, France",
			"status": "upcoming",
		},
	}
	c.JSON(http.StatusOK, mockTrips)
}

func (tc *TripController) GetTrip(c *gin.Context) {
	tripID := c.Param("id")
	c.JSON(http.StatusOK, gin.H{
		"id": tripID,
		"title": "Paris Adventure",
		"destination": "Paris, France",
	})
}

func (tc *TripController) UpdateTrip(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Trip updated"})
}

func (tc *TripController) DeleteTrip(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Trip deleted"})
}

func (tc *TripController) GetDestinations(c *gin.Context) {
	mockDestinations := []gin.H{
		{
			"id": "1",
			"name": "Paris",
			"country": "France",
			"description": "The City of Light",
		},
	}
	c.JSON(http.StatusOK, mockDestinations)
}

func (tc *TripController) SearchDestinations(c *gin.Context) {
	c.JSON(http.StatusOK, []gin.H{
		{
			"id": "1",
			"name": "Paris",
			"country": "France",
		},
	})
}

func (tc *TripController) GetPlacesByCity(c *gin.Context) {
	city := c.Param("city")
	c.JSON(http.StatusOK, []gin.H{
		{
			"id": "1",
			"name": "Famous Landmark in " + city,
		},
	})
}

func (tc *TripController) AddItineraryItem(c *gin.Context) {
	c.JSON(http.StatusCreated, gin.H{"message": "Item added"})
}

func (tc *TripController) RemoveItineraryItem(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Item removed"})
}
