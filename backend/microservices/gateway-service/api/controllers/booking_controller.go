package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/gateway-service/api/models"
	"solo-travellers-backend/shared/rabbitmq"
)

type BookingController struct {
	rabbitClient *rabbitmq.RabbitMQClient
}

func NewBookingController(rabbitClient *rabbitmq.RabbitMQClient) *BookingController {
	return &BookingController{
		rabbitClient: rabbitClient,
	}
}

func (bc *BookingController) BookHotel(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var booking models.Booking
	if err := c.ShouldBindJSON(&booking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	booking.Type = "hotel"
	booking.Provider = "booking.com"
	booking.Status = "pending"
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	message := rabbitmq.Message{
		Type:    "booking_hotel",
		Payload: booking,
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process hotel booking"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Hotel booking initiated",
		"booking_id": booking.ID,
	})
}

func (bc *BookingController) BookRestaurant(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var booking models.Booking
	if err := c.ShouldBindJSON(&booking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	booking.Type = "restaurant"
	booking.Provider = "thefork"
	booking.Status = "pending"
	booking.CreatedAt = time.Now()
	booking.UpdatedAt = time.Now()

	message := rabbitmq.Message{
		Type:    "booking_restaurant",
		Payload: booking,
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process restaurant booking"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "Restaurant booking initiated",
		"booking_id": booking.ID,
	})
}

func (bc *BookingController) GetBookings(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type:    "booking_get_all",
		Payload: map[string]string{"user_id": userID},
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get bookings"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Bookings request sent"})
}

func (bc *BookingController) GetBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type: "booking_get",
		Payload: map[string]string{
			"booking_id": bookingID,
			"user_id":    userID,
		},
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking request sent"})
}

func (bc *BookingController) CancelBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID := c.GetHeader("X-User-ID")
	
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type: "booking_cancel",
		Payload: map[string]string{
			"booking_id": bookingID,
			"user_id":    userID,
		},
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancellation initiated"})
}
