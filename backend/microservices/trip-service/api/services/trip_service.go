package services

import (
	"context"
	"errors"
	"regexp"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"solo-travellers-backend/microservices/trip-service/api/models"
	"solo-travellers-backend/shared/mongodb"
)

var (
	ErrTripNotFound = errors.New("trip not found")
	ErrNotTripOwner = errors.New("you do not own this trip")
)

// InputError reports a request the client can fix (bad ID, date or status).
type InputError struct{ msg string }

func (e *InputError) Error() string { return e.msg }

func newInputError(msg string) error { return &InputError{msg: msg} }

type TripService struct {
	db         *mongodb.MongoDBClient
	collection *mongo.Collection
}

func NewTripService(db *mongodb.MongoDBClient) *TripService {
	return &TripService{
		db:         db,
		collection: db.GetCollection("trips"),
	}
}

// CreateTrip creates a new trip
func (s *TripService) CreateTrip(userID string, req models.CreateTripRequest) (*models.Trip, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Parse dates
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, newInputError("invalid start date format")
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		return nil, newInputError("invalid end date format")
	}

	// Validate date logic
	if endDate.Before(startDate) {
		return nil, newInputError("end date must be after start date")
	}

	// Default currency if not provided
	currency := req.Currency
	if currency == "" {
		currency = "USD"
	}

	tripType := req.Type
	if tripType == "" {
		tripType = "manual"
	}

	itinerary, err := newItineraryItems(req.Itinerary)
	if err != nil {
		return nil, err
	}

	// Create trip
	trip := &models.Trip{
		ID:          primitive.NewObjectID(),
		UserID:      userObjectID,
		Title:       req.Title,
		Description: req.Description,
		Destination: req.Destination,
		StartDate:   startDate,
		EndDate:     endDate,
		Budget:      req.Budget,
		Currency:    currency,
		Interests:   req.Interests,
		TravelStyle: req.TravelStyle,
		Itinerary:   itinerary,
		Status:      "planning",
		Type:        tripType,
		Metadata:    req.Metadata,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Insert into database
	_, err = s.collection.InsertOne(context.TODO(), trip)
	if err != nil {
		return nil, errors.New("failed to create trip")
	}

	return trip, nil
}

// maxItineraryItems caps how many items one create request may carry.
const maxItineraryItems = 200

// newItineraryItems validates and converts itinerary items sent with a new trip.
func newItineraryItems(reqs []models.AddItineraryItemRequest) ([]models.ItineraryItem, error) {
	if len(reqs) > maxItineraryItems {
		return nil, newInputError("too many itinerary items")
	}
	items := make([]models.ItineraryItem, 0, len(reqs))
	now := time.Now()
	for _, req := range reqs {
		if req.Day < 1 {
			return nil, newInputError("itinerary item day must be 1 or more")
		}
		if req.Title == "" {
			return nil, newInputError("itinerary item title is required")
		}
		items = append(items, models.ItineraryItem{
			ID:          primitive.NewObjectID(),
			Day:         req.Day,
			Time:        req.Time,
			Title:       req.Title,
			Description: req.Description,
			Location:    req.Location,
			Category:    req.Category,
			Cost:        req.Cost,
			Duration:    req.Duration,
			CreatedAt:   now,
		})
	}
	return items, nil
}

// GetTripByID retrieves a trip by ID
func (s *TripService) GetTripByID(tripID string) (*models.Trip, error) {
	objectID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		return nil, newInputError("invalid trip ID")
	}

	var trip models.Trip
	err = s.collection.FindOne(context.TODO(), bson.M{"_id": objectID}).Decode(&trip)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, ErrTripNotFound
		}
		return nil, errors.New("failed to retrieve trip")
	}

	return &trip, nil
}

// GetUserTrips retrieves all trips for a user
func (s *TripService) GetUserTrips(userID string, status string, limit, offset int) ([]models.Trip, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Build filter
	filter := bson.M{"user_id": userObjectID}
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
		return nil, errors.New("failed to retrieve trips")
	}
	defer cursor.Close(context.TODO())

	trips := []models.Trip{} // never nil, so the JSON is [] rather than null
	err = cursor.All(context.TODO(), &trips)
	if err != nil {
		return nil, errors.New("failed to decode trips")
	}

	return trips, nil
}

// UpdateTrip updates an existing trip
func (s *TripService) UpdateTrip(tripID string, userID string, req models.UpdateTripRequest) (*models.Trip, error) {
	// Verify ownership
	trip, err := s.GetTripByID(tripID)
	if err != nil {
		return nil, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	if trip.UserID != userObjectID {
		return nil, ErrNotTripOwner
	}

	// Build update document
	updateDoc := bson.M{
		"updated_at": time.Now(),
	}

	if req.Title != "" {
		updateDoc["title"] = req.Title
	}
	if req.Description != nil {
		updateDoc["description"] = *req.Description
	}
	if req.Destination != "" {
		updateDoc["destination"] = req.Destination
	}
	if req.StartDate != "" {
		startDate, err := time.Parse("2006-01-02", req.StartDate)
		if err != nil {
			return nil, newInputError("invalid start date format")
		}
		updateDoc["start_date"] = startDate
	}
	if req.EndDate != "" {
		endDate, err := time.Parse("2006-01-02", req.EndDate)
		if err != nil {
			return nil, newInputError("invalid end date format")
		}
		updateDoc["end_date"] = endDate
	}
	newStart, newEnd := trip.StartDate, trip.EndDate
	if v, ok := updateDoc["start_date"].(time.Time); ok {
		newStart = v
	}
	if v, ok := updateDoc["end_date"].(time.Time); ok {
		newEnd = v
	}
	if newEnd.Before(newStart) {
		return nil, newInputError("end date must be after start date")
	}
	if req.Budget != nil {
		if *req.Budget < 0 {
			return nil, newInputError("budget cannot be negative")
		}
		updateDoc["budget"] = *req.Budget
	}
	if req.Currency != "" {
		updateDoc["currency"] = req.Currency
	}
	if req.Status != "" {
		if req.Status != "planning" && req.Status != "confirmed" && req.Status != "completed" && req.Status != "cancelled" {
			return nil, newInputError("invalid status")
		}
		updateDoc["status"] = req.Status
	}
	if req.Metadata != nil {
		updateDoc["metadata"] = req.Metadata
	}

	// Update trip
	objectID, _ := primitive.ObjectIDFromHex(tripID)
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$set": updateDoc},
	)
	if err != nil {
		return nil, errors.New("failed to update trip")
	}

	// Return updated trip
	return s.GetTripByID(tripID)
}

// DeleteTrip deletes a trip
func (s *TripService) DeleteTrip(tripID string, userID string) error {
	// Verify ownership
	trip, err := s.GetTripByID(tripID)
	if err != nil {
		return err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return newInputError("invalid user ID")
	}

	if trip.UserID != userObjectID {
		return ErrNotTripOwner
	}

	// Delete trip
	objectID, _ := primitive.ObjectIDFromHex(tripID)
	result, err := s.collection.DeleteOne(context.TODO(), bson.M{"_id": objectID})
	if err != nil {
		return errors.New("failed to delete trip")
	}

	if result.DeletedCount == 0 {
		return ErrTripNotFound
	}

	return nil
}

// AddItineraryItem adds an item to a trip's itinerary
func (s *TripService) AddItineraryItem(tripID string, userID string, req models.AddItineraryItemRequest) (*models.Trip, error) {
	// Verify ownership
	trip, err := s.GetTripByID(tripID)
	if err != nil {
		return nil, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	if trip.UserID != userObjectID {
		return nil, ErrNotTripOwner
	}

	// Create itinerary item
	item := models.ItineraryItem{
		ID:          primitive.NewObjectID(),
		Day:         req.Day,
		Time:        req.Time,
		Title:       req.Title,
		Description: req.Description,
		Location:    req.Location,
		Category:    req.Category,
		Cost:        req.Cost,
		Duration:    req.Duration,
		CreatedAt:   time.Now(),
	}

	// Add to itinerary
	objectID, _ := primitive.ObjectIDFromHex(tripID)
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$push": bson.M{"itinerary": item}},
	)
	if err != nil {
		return nil, errors.New("failed to add itinerary item")
	}

	// Return updated trip
	return s.GetTripByID(tripID)
}

// RemoveItineraryItem removes an item from a trip's itinerary
func (s *TripService) RemoveItineraryItem(tripID string, userID string, itemID string) (*models.Trip, error) {
	// Verify ownership
	trip, err := s.GetTripByID(tripID)
	if err != nil {
		return nil, err
	}

	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	if trip.UserID != userObjectID {
		return nil, ErrNotTripOwner
	}

	// Remove from itinerary
	itemObjectID, err := primitive.ObjectIDFromHex(itemID)
	if err != nil {
		return nil, newInputError("invalid item ID")
	}

	objectID, _ := primitive.ObjectIDFromHex(tripID)
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$pull": bson.M{"itinerary": bson.M{"_id": itemObjectID}}},
	)
	if err != nil {
		return nil, errors.New("failed to remove itinerary item")
	}

	// Return updated trip
	return s.GetTripByID(tripID)
}

// SearchTrips searches for trips by destination or title
func (s *TripService) SearchTrips(userID string, query string, limit int) ([]models.Trip, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Create search filter
	filter := bson.M{
		"user_id": userObjectID,
		"$or": []bson.M{
			{"title": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
			{"description": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
			{"destination": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
		},
	}

	opts := options.Find()
	opts.SetSort(bson.D{bson.E{Key: "created_at", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := s.collection.Find(context.TODO(), filter, opts)
	if err != nil {
		return nil, errors.New("failed to search trips")
	}
	defer cursor.Close(context.TODO())

	trips := []models.Trip{}
	err = cursor.All(context.TODO(), &trips)
	if err != nil {
		return nil, errors.New("failed to decode search results")
	}

	return trips, nil
}

// GetTripStats returns statistics for a user's trips
func (s *TripService) GetTripStats(userID string) (map[string]interface{}, error) {
	userObjectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, newInputError("invalid user ID")
	}

	// Count trips by status
	pipeline := []bson.M{
		{"$match": bson.M{"user_id": userObjectID}},
		{"$group": bson.M{
			"_id":          "$status",
			"count":        bson.M{"$sum": 1},
			"total_budget": bson.M{"$sum": "$budget"},
		}},
	}

	cursor, err := s.collection.Aggregate(context.TODO(), pipeline)
	if err != nil {
		return nil, errors.New("failed to get trip statistics")
	}
	defer cursor.Close(context.TODO())

	var results []bson.M
	err = cursor.All(context.TODO(), &results)
	if err != nil {
		return nil, errors.New("failed to decode statistics")
	}

	stats := map[string]interface{}{
		"total_trips":  0,
		"planning":     0,
		"confirmed":    0,
		"completed":    0,
		"total_budget": 0.0,
		"destinations": []string{},
	}

	totalTrips := 0
	totalBudget := 0.0

	for _, result := range results {
		status, _ := result["_id"].(string)
		count, _ := result["count"].(int32)
		budget, _ := result["total_budget"].(float64)
		if status == "" {
			status = "planning"
		}

		prev, _ := stats[status].(int)
		stats[status] = prev + int(count)
		totalTrips += int(count)
		totalBudget += budget
	}

	stats["total_trips"] = totalTrips
	stats["total_budget"] = totalBudget

	return stats, nil
}
