package controllers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/booking-service/api/models"
	"solo-travellers-backend/microservices/booking-service/api/services"
	"solo-travellers-backend/shared/auth"
	"solo-travellers-backend/shared/validation"
)

type BookingController struct {
	bookingService *services.BookingService
}

func NewBookingController(bookingService *services.BookingService) *BookingController {
	return &BookingController{bookingService: bookingService}
}

// RegisterRoutes mounts the booking endpoints under /api/v1/bookings. They
// rely on the gateway having set X-User-ID from the caller's JWT.
func (bc *BookingController) RegisterRoutes(r *gin.Engine) {
	bookings := r.Group("/api/v1/bookings")
	bookings.POST("/hotels", bc.BookHotel)
	bookings.POST("/hotels/search", bc.SearchHotels)
	bookings.POST("/restaurants", bc.BookRestaurant)
	bookings.POST("/restaurants/search", bc.SearchRestaurants)
	bookings.GET("", bc.GetBookings)
	bookings.GET("/stats", bc.GetBookingStats)
	bookings.GET("/trip/:tripId", bc.GetTripBookings)
	bookings.GET("/:id", bc.GetBooking)
	bookings.POST("/:id/confirm", bc.ConfirmBooking)
	bookings.DELETE("/:id", bc.CancelBooking)
}

func (bc *BookingController) BookHotel(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.HotelBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	// Create hotel booking using service
	booking, err := bc.bookingService.CreateHotelBooking(userID, req)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Hotel booking created successfully",
		"booking": booking,
	})
}

func (bc *BookingController) BookRestaurant(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.RestaurantBookingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	// Create restaurant booking using service
	booking, err := bc.bookingService.CreateRestaurantBooking(userID, req)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Restaurant booking created successfully",
		"booking": booking,
	})
}

func (bc *BookingController) GetBookings(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Get query parameters
	bookingType := c.Query("type")
	status := c.Query("status")
	limitStr := c.DefaultQuery("limit", "10")
	offsetStr := c.DefaultQuery("offset", "0")

	limit, _ := strconv.Atoi(limitStr)
	offset, _ := strconv.Atoi(offsetStr)

	// Get bookings using service
	bookings, err := bc.bookingService.GetUserBookings(userID, bookingType, status, limit, offset)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Bookings retrieved successfully",
		"bookings": bookings,
	})
}

func (bc *BookingController) GetBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Get booking using service
	booking, err := bc.bookingService.GetBookingByID(bookingID)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	// Verify ownership
	if booking.UserID.Hex() != userID {
		c.JSON(http.StatusForbidden, gin.H{"error": services.ErrNotBookingOwner.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking retrieved successfully",
		"booking": booking,
	})
}

func (bc *BookingController) CancelBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Cancel booking using service
	booking, err := bc.bookingService.CancelBooking(bookingID, userID)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking cancelled successfully",
		"booking": booking,
	})
}

// Additional methods for hotel and restaurant search
func (bc *BookingController) SearchHotels(c *gin.Context) {
	var searchQuery struct {
		City     string `json:"city" binding:"required"`
		CheckIn  string `json:"check_in" binding:"required"`
		CheckOut string `json:"check_out" binding:"required"`
		Guests   int    `json:"guests" binding:"required,min=1"`
		Rooms    int    `json:"rooms" binding:"required,min=1"`
		Budget   string `json:"budget"`
	}

	if err := c.ShouldBindJSON(&searchQuery); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	// Parse dates
	checkIn, err := time.Parse("2006-01-02", searchQuery.CheckIn)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid check-in date format"})
		return
	}

	checkOut, err := time.Parse("2006-01-02", searchQuery.CheckOut)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid check-out date format"})
		return
	}

	// Search hotels using service
	hotels, err := bc.bookingService.SearchHotels(searchQuery.City, checkIn, checkOut, searchQuery.Rooms, searchQuery.Guests)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Hotel search completed",
		"hotels":  hotels,
	})
}

func (bc *BookingController) SearchRestaurants(c *gin.Context) {
	var searchQuery struct {
		City    string `json:"city" binding:"required"`
		Date    string `json:"date" binding:"required"`
		Time    string `json:"time" binding:"required"`
		Guests  int    `json:"guests" binding:"required,min=1"`
		Cuisine string `json:"cuisine"`
	}

	if err := c.ShouldBindJSON(&searchQuery); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	// Parse date and time
	reservationDateTime, err := time.Parse("2006-01-02T15:04", searchQuery.Date+"T"+searchQuery.Time)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date or time format"})
		return
	}

	// Search restaurants using service
	restaurants, err := bc.bookingService.SearchRestaurants(searchQuery.City, reservationDateTime, searchQuery.Guests)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Restaurant search completed",
		"restaurants": restaurants,
	})
}

// Additional methods for booking management
func (bc *BookingController) GetTripBookings(c *gin.Context) {
	tripID := c.Param("tripId")
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Get trip bookings using service
	bookings, err := bc.bookingService.GetTripBookings(tripID, userID)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":  "Trip bookings retrieved successfully",
		"bookings": bookings,
	})
}

func (bc *BookingController) ConfirmBooking(c *gin.Context) {
	bookingID := c.Param("id")
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Confirm booking using service
	booking, err := bc.bookingService.ConfirmBooking(bookingID, userID)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking confirmed successfully",
		"booking": booking,
	})
}

func (bc *BookingController) GetBookingStats(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	// Get booking statistics using service
	stats, err := bc.bookingService.GetBookingStats(userID)
	if err != nil {
		c.JSON(bookingStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Booking statistics retrieved successfully",
		"stats":   stats,
	})
}

// bookingStatus maps service errors to HTTP status codes.
func bookingStatus(err error) int {
	var inputErr *services.InputError
	switch {
	case errors.As(err, &inputErr):
		return http.StatusBadRequest
	case errors.Is(err, services.ErrBookingNotFound):
		return http.StatusNotFound
	case errors.Is(err, services.ErrNotBookingOwner):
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
