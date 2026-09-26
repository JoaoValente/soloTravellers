package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"solo-travellers-backend/microservices/booking-service/api/models"
	"solo-travellers-backend/shared/mongodb"
)

var (
	ErrBookingNotFound = errors.New("booking not found")
	ErrNotBookingOwner = errors.New("you do not own this booking")
)

// InputError reports a request the client can fix (bad ID, date or status).
type InputError struct{ msg string }

func (e *InputError) Error() string { return e.msg }

func newInputError(msg string) error { return &InputError{msg: msg} }

type BookingService struct {
	db         *mongodb.MongoDBClient
	collection *mongo.Collection
}

func NewBookingService(db *mongodb.MongoDBClient) *BookingService {
	return &BookingService{
		db:         db,
		collection: db.GetCollection("bookings"),
	}
}

// CreateHotelBooking creates a new hotel booking
func (s *BookingService) CreateHotelBooking(userID string, req models.HotelBookingRequest) (*models.Booking, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Parse dates
	checkIn, err := time.Parse("2006-01-02", req.CheckIn)
	if err != nil {
		return nil, newInputError("invalid check-in date format")
	}

	checkOut, err := time.Parse("2006-01-02", req.CheckOut)
	if err != nil {
		return nil, newInputError("invalid check-out date format")
	}

	// Validate date logic
	if checkOut.Before(checkIn) || checkOut.Equal(checkIn) {
		return nil, newInputError("check-out date must be after check-in date")
	}

	// Parse trip ID if provided
	var tripObjectID primitive.ObjectID
	if req.TripID != "" {
		tripObjectID, err = primitive.ObjectIDFromHex(req.TripID)
		if err != nil {
			return nil, newInputError("invalid trip ID")
		}
	}

	// Default currency if not provided
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	// Generate confirmation number
	confirmationNumber := s.generateConfirmationNumber()

	// Create booking
	booking := &models.Booking{
		ID:                 primitive.NewObjectID(),
		UserID:             userObjectID,
		TripID:             tripObjectID,
		Type:               "hotel",
		ProviderID:         req.HotelID,
		Provider:           "booking.com", // Default provider
		Name:               "",            // Will be filled from hotel details
		CheckIn:            checkIn,
		CheckOut:           checkOut,
		Guests:             req.Guests,
		Rooms:              req.Rooms,
		TotalCost:          req.TotalPrice,
		Currency:           currency,
		Status:             "pending",
		ConfirmationNumber: confirmationNumber,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	// Insert into database
	_, err = s.collection.InsertOne(context.TODO(), booking)
	if err != nil {
		return nil, errors.New("failed to create hotel booking")
	}

	return booking, nil
}

// CreateRestaurantBooking creates a new restaurant booking
func (s *BookingService) CreateRestaurantBooking(userID string, req models.RestaurantBookingRequest) (*models.Booking, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Parse date and time
	reservationDateTime, err := time.Parse("2006-01-02T15:04", req.Date+"T"+req.Time)
	if err != nil {
		return nil, newInputError("invalid date or time format")
	}

	// Validate reservation is in the future
	if reservationDateTime.Before(time.Now()) {
		return nil, newInputError("reservation time must be in the future")
	}

	// Parse trip ID if provided
	var tripObjectID primitive.ObjectID
	if req.TripID != "" {
		tripObjectID, err = primitive.ObjectIDFromHex(req.TripID)
		if err != nil {
			return nil, newInputError("invalid trip ID")
		}
	}

	// Generate confirmation number
	confirmationNumber := s.generateConfirmationNumber()

	// Create booking
	booking := &models.Booking{
		ID:                 primitive.NewObjectID(),
		UserID:             userObjectID,
		TripID:             tripObjectID,
		Type:               "restaurant",
		ProviderID:         req.RestaurantID,
		Provider:           "thefork", // Default provider
		Name:               "",        // Will be filled from restaurant details
		ReservationTime:    reservationDateTime,
		Guests:             req.Guests,
		SpecialRequests:    req.SpecialRequests,
		TotalCost:          0, // Restaurant bookings typically don't have upfront cost
		Currency:           "USD",
		Status:             "pending",
		ConfirmationNumber: confirmationNumber,
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	// Insert into database
	_, err = s.collection.InsertOne(context.TODO(), booking)
	if err != nil {
		return nil, errors.New("failed to create restaurant booking")
	}

	return booking, nil
}

// GetBookingByID retrieves a booking by ID
func (s *BookingService) GetBookingByID(bookingID string) (*models.Booking, error) {
	objectID, err := primitive.ObjectIDFromHex(bookingID)
	if err != nil {
		return nil, newInputError("invalid booking ID")
	}

	var booking models.Booking
	err = s.collection.FindOne(context.TODO(), bson.M{"_id": objectID}).Decode(&booking)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrBookingNotFound
		}
		return nil, errors.New("failed to retrieve booking")
	}

	return &booking, nil
}

// GetUserBookings retrieves all bookings for a user
func (s *BookingService) GetUserBookings(userID string, bookingType string, status string, limit, offset int) ([]models.Booking, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Build filter
	filter := bson.M{"user_id": userObjectID}
	if bookingType != "" {
		filter["type"] = bookingType
	}
	if status != "" {
		filter["status"] = status
	}

	// Build options
	opts := options.Find()
	opts.SetSort(bson.D{bson.E{Key: "created_at", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}
	if offset > 0 {
		opts.SetSkip(int64(offset))
	}

	cursor, err := s.collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, errors.New("failed to retrieve bookings")
	}
	defer cursor.Close(context.TODO())

	bookings := []models.Booking{} // never nil, so the JSON is [] rather than null
	err = cursor.All(context.TODO(), &bookings)
	if err != nil {
		return nil, errors.New("failed to decode bookings")
	}

	return bookings, nil
}

// GetTripBookings retrieves all bookings for a specific trip
func (s *BookingService) GetTripBookings(tripID string, userID string) ([]models.Booking, error) {
	tripObjectID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		return nil, newInputError("invalid trip ID")
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	filter := bson.M{
		"trip_id": tripObjectID,
		"user_id": userObjectID,
	}

	opts := options.Find()
	opts.SetSort(bson.D{bson.E{Key: "created_at", Value: -1}})

	cursor, err := s.collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, errors.New("failed to retrieve trip bookings")
	}
	defer cursor.Close(context.TODO())

	bookings := []models.Booking{} // never nil, so the JSON is [] rather than null
	err = cursor.All(context.TODO(), &bookings)
	if err != nil {
		return nil, errors.New("failed to decode trip bookings")
	}

	return bookings, nil
}

// UpdateBookingStatus updates the status of a booking
func (s *BookingService) UpdateBookingStatus(bookingID string, userID string, status string) (*models.Booking, error) {
	// Verify ownership
	booking, err := s.GetBookingByID(bookingID)
	if err != nil {
		return nil, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	if booking.UserID != userObjectID {
		return nil, ErrNotBookingOwner
	}

	// Validate status
	validStatuses := []string{"pending", "confirmed", "cancelled"}
	isValidStatus := false
	for _, validStatus := range validStatuses {
		if status == validStatus {
			isValidStatus = true
			break
		}
	}
	if !isValidStatus {
		return nil, newInputError("invalid booking status")
	}

	// Update booking
	objectID, _ := primitive.ObjectIDFromHex(bookingID)
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{
			"status":     status,
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return nil, errors.New("failed to update booking status")
	}

	// Return updated booking
	return s.GetBookingByID(bookingID)
}

// CancelBooking cancels a booking
func (s *BookingService) CancelBooking(bookingID string, userID string) (*models.Booking, error) {
	return s.UpdateBookingStatus(bookingID, userID, "cancelled")
}

// ConfirmBooking confirms a booking
func (s *BookingService) ConfirmBooking(bookingID string, userID string) (*models.Booking, error) {
	return s.UpdateBookingStatus(bookingID, userID, "confirmed")
}

// DeleteBooking deletes a booking
func (s *BookingService) DeleteBooking(bookingID string, userID string) error {
	// Verify ownership
	booking, err := s.GetBookingByID(bookingID)
	if err != nil {
		return err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return newInputError("invalid user ID")
	}

	if booking.UserID != userObjectID {
		return ErrNotBookingOwner
	}

	// Delete booking
	objectID, _ := primitive.ObjectIDFromHex(bookingID)
	result, err := s.collection.DeleteOne(context.TODO(), bson.M{"_id": objectID})
	if err != nil {
		return errors.New("failed to delete booking")
	}

	if result.DeletedCount == 0 {
		return ErrBookingNotFound
	}

	return nil
}

// SearchHotels searches for hotels using external APIs
func (s *BookingService) SearchHotels(destination string, checkIn, checkOut time.Time, rooms, guests int) ([]models.Hotel, error) {
	// This would integrate with booking.com API or other hotel APIs
	// For now, return mock data
	hotels := []models.Hotel{
		{
			ID:            "hotel_1",
			Name:          "Sample Hotel",
			Description:   "A comfortable hotel in " + destination,
			PricePerNight: 150.0,
			Currency:      "USD",
			Rating:        4.2,
			Amenities:     []string{"WiFi", "Pool", "Gym"},
			Provider:      "booking.com",
			ProviderID:    "hotel_1",
			Availability:  true,
			CheckIn:       checkIn,
			CheckOut:      checkOut,
		},
	}

	return hotels, nil
}

// SearchRestaurants searches for restaurants using external APIs
func (s *BookingService) SearchRestaurants(location string, date time.Time, guests int) ([]models.Restaurant, error) {
	// This would integrate with TheFork API or other restaurant APIs
	// For now, return mock data
	restaurants := []models.Restaurant{
		{
			ID:           "restaurant_1",
			Name:         "Sample Restaurant",
			Description:  "A fine dining restaurant in " + location,
			Cuisine:      "International",
			Rating:       4.5,
			PriceLevel:   3,
			Provider:     "thefork",
			ProviderID:   "restaurant_1",
			Availability: true,
			OpeningHours: "11:00 - 23:00",
		},
	}

	return restaurants, nil
}

// GetBookingStats returns booking statistics for a user
func (s *BookingService) GetBookingStats(userID string) (map[string]interface{}, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Count bookings by type and status
	pipeline := []bson.M{
		{"$match": bson.M{"user_id": userObjectID}},
		{"$group": bson.M{
			"_id": bson.M{
				"type":   "$type",
				"status": "$status",
			},
			"count":      bson.M{"$sum": 1},
			"total_cost": bson.M{"$sum": "$total_cost"},
		}},
	}

	cursor, err := s.collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, errors.New("failed to get booking statistics")
	}
	defer cursor.Close(context.TODO())

	var results []bson.M
	err = cursor.All(context.TODO(), &results)
	if err != nil {
		return nil, errors.New("failed to decode statistics")
	}

	stats := map[string]interface{}{
		"total_bookings":      0,
		"hotel_bookings":      0,
		"restaurant_bookings": 0,
		"confirmed":           0,
		"pending":             0,
		"cancelled":           0,
		"total_spent":         0.0,
	}

	totalBookings := 0
	totalSpent := 0.0

	for _, result := range results {
		group := result["_id"].(bson.M)
		bookingType := group["type"].(string)
		status := group["status"].(string)
		count := int(result["count"].(int32))
		cost := result["total_cost"].(float64)

		key := bookingType + "_bookings"
		if currentCount, exists := stats[key]; exists {
			stats[key] = currentCount.(int) + count
		}

		if currentCount, exists := stats[status]; exists {
			stats[status] = currentCount.(int) + count
		}

		totalBookings += count
		totalSpent += cost
	}

	stats["total_bookings"] = totalBookings
	stats["total_spent"] = totalSpent

	return stats, nil
}

// generateConfirmationNumber generates a unique confirmation number
func (s *BookingService) generateConfirmationNumber() string {
	return fmt.Sprintf("BK%d", time.Now().Unix())
}
