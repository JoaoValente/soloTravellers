package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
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
	var hotelBooking struct {
		HotelID    string    `json:"hotel_id" binding:"required"`
		CheckIn    string    `json:"check_in" binding:"required"`
		CheckOut   string    `json:"check_out" binding:"required"`
		Rooms      int       `json:"rooms" binding:"required,min=1"`
		Guests     int       `json:"guests" binding:"required,min=1"`
		TotalPrice float64   `json:"total_price,omitempty"`
		Currency   string    `json:"currency,omitempty"`
		TripID     string    `json:"trip_id,omitempty"`
	}

	if err := c.ShouldBindJSON(&hotelBooking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	bookingData := map[string]interface{}{
		"user_id":     userID,
		"type":        "hotel",
		"hotel_id":    hotelBooking.HotelID,
		"check_in":    hotelBooking.CheckIn,
		"check_out":   hotelBooking.CheckOut,
		"rooms":       hotelBooking.Rooms,
		"guests":      hotelBooking.Guests,
		"total_price": hotelBooking.TotalPrice,
		"currency":    hotelBooking.Currency,
		"trip_id":     hotelBooking.TripID,
		"created_at":  time.Now(),
	}

	message := rabbitmq.Message{
		Type:    "booking_create_hotel",
		Payload: bookingData,
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to book hotel"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Hotel booking initiated",
	})
}

func (bc *BookingController) BookRestaurant(c *gin.Context) {
	var restaurantBooking struct {
		RestaurantID string    `json:"restaurant_id" binding:"required"`
		Date         string    `json:"date" binding:"required"`
		Time         string    `json:"time" binding:"required"`
		Guests       int       `json:"guests" binding:"required,min=1"`
		SpecialReqs  string    `json:"special_requests,omitempty"`
		TripID       string    `json:"trip_id,omitempty"`
	}

	if err := c.ShouldBindJSON(&restaurantBooking); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	bookingData := map[string]interface{}{
		"user_id":          userID,
		"type":             "restaurant",
		"restaurant_id":    restaurantBooking.RestaurantID,
		"date":             restaurantBooking.Date,
		"time":             restaurantBooking.Time,
		"guests":           restaurantBooking.Guests,
		"special_requests": restaurantBooking.SpecialReqs,
		"trip_id":          restaurantBooking.TripID,
		"created_at":       time.Now(),
	}

	message := rabbitmq.Message{
		Type:    "booking_create_restaurant",
		Payload: bookingData,
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to book restaurant"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Restaurant booking initiated",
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
			"user_id":    userID,
			"booking_id": bookingID,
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
			"user_id":    userID,
			"booking_id": bookingID,
		},
	}

	if err := bc.rabbitClient.PublishMessage("booking_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to cancel booking"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Booking cancellation initiated"})
}
