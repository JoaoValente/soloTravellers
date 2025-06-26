package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	mongoClient "solo-travellers-backend/shared/mongodb"
	rabbitClient "solo-travellers-backend/shared/rabbitmq"
)

type Booking struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID      primitive.ObjectID `json:"user_id" bson:"user_id"`
	TripID      primitive.ObjectID `json:"trip_id" bson:"trip_id"`
	Type        string             `json:"type" bson:"type"` // hotel, restaurant, activity, transport
	Provider    string             `json:"provider" bson:"provider"` // booking.com, thefork, etc.
	ExternalID  string             `json:"external_id" bson:"external_id"`
	Title       string             `json:"title" bson:"title"`
	Description string             `json:"description" bson:"description"`
	Location    string             `json:"location" bson:"location"`
	StartDate   time.Time          `json:"start_date" bson:"start_date"`
	EndDate     time.Time          `json:"end_date" bson:"end_date"`
	Price       float64            `json:"price" bson:"price"`
	Currency    string             `json:"currency" bson:"currency"`
	Status      string             `json:"status" bson:"status"` // pending, confirmed, cancelled
	Details     map[string]interface{} `json:"details" bson:"details"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

type BookingMessage struct {
	Action string      `json:"action"`
	Data   interface{} `json:"data"`
}

var (
	mongoDb            *mongo.Database
	rabbitConn         *amqp091.Connection
	rabbitCh           *amqp091.Channel
	bookingsCollection *mongo.Collection
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize MongoDB
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	var err error
	mongoDb, err = mongoClient.Connect(mongoURI, "solo_travellers")
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	bookingsCollection = mongoDb.Collection("bookings")

	// Initialize RabbitMQ
	rabbitURI := os.Getenv("RABBITMQ_URI")
	if rabbitURI == "" {
		rabbitURI = "amqp://guest:guest@localhost:5672/"
	}

	rabbitConn, rabbitCh, err = rabbitClient.Connect(rabbitURI)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitConn.Close()
	defer rabbitCh.Close()

	// Start consuming messages
	go consumeBookingMessages()

	// Setup Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.Default())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "booking-service"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8083"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Booking service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down booking service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Booking service stopped")
}

func consumeBookingMessages() {
	// Declare queue
	q, err := rabbitCh.QueueDeclare(
		"booking_queue", // name
		true,            // durable
		false,           // delete when unused
		false,           // exclusive
		false,           // no-wait
		nil,             // arguments
	)
	if err != nil {
		log.Fatalf("Failed to declare queue: %v", err)
	}

	// Consume messages
	msgs, err := rabbitCh.Consume(
		q.Name, // queue
		"",     // consumer
		true,   // auto-ack
		false,  // exclusive
		false,  // no-local
		false,  // no-wait
		nil,    // args
	)
	if err != nil {
		log.Fatalf("Failed to register consumer: %v", err)
	}

	log.Println("Waiting for booking messages...")

	for msg := range msgs {
		var bookingMsg BookingMessage
		if err := json.Unmarshal(msg.Body, &bookingMsg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		log.Printf("Received booking message: %s", bookingMsg.Action)

		switch bookingMsg.Action {
		case "create_booking":
			handleCreateBooking(bookingMsg.Data)
		case "get_booking":
			handleGetBooking(bookingMsg.Data)
		case "update_booking":
			handleUpdateBooking(bookingMsg.Data)
		case "cancel_booking":
			handleCancelBooking(bookingMsg.Data)
		case "list_bookings":
			handleListBookings(bookingMsg.Data)
		case "search_hotels":
			handleSearchHotels(bookingMsg.Data)
		case "search_restaurants":
			handleSearchRestaurants(bookingMsg.Data)
		case "search_activities":
			handleSearchActivities(bookingMsg.Data)
		default:
			log.Printf("Unknown action: %s", bookingMsg.Action)
		}
	}
}

func handleCreateBooking(data interface{}) {
	bookingData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid booking data format")
		return
	}

	userIDStr := getString(bookingData, "user_id")
	if userIDStr == "" {
		log.Printf("User ID is required")
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	tripIDStr := getString(bookingData, "trip_id")
	var tripID primitive.ObjectID
	if tripIDStr != "" {
		tripID, err = primitive.ObjectIDFromHex(tripIDStr)
		if err != nil {
			log.Printf("Invalid trip ID format: %v", err)
			return
		}
	}

	booking := Booking{
		UserID:      userID,
		TripID:      tripID,
		Type:        getString(bookingData, "type"),
		Provider:    getString(bookingData, "provider"),
		ExternalID:  getString(bookingData, "external_id"),
		Title:       getString(bookingData, "title"),
		Description: getString(bookingData, "description"),
		Location:    getString(bookingData, "location"),
		Price:       getFloat(bookingData, "price"),
		Currency:    getString(bookingData, "currency"),
		Status:      "pending",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Parse dates
	if startDateStr := getString(bookingData, "start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			booking.StartDate = startDate
		}
	}
	if endDateStr := getString(bookingData, "end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			booking.EndDate = endDate
		}
	}

	// Parse details
	if details, ok := bookingData["details"].(map[string]interface{}); ok {
		booking.Details = details
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := bookingsCollection.InsertOne(ctx, booking)
	if err != nil {
		log.Printf("Failed to create booking: %v", err)
		return
	}

	log.Printf("Booking created with ID: %v", result.InsertedID)
}

func handleGetBooking(data interface{}) {
	bookingData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid booking data format")
		return
	}

	bookingID := getString(bookingData, "id")
	if bookingID == "" {
		log.Printf("Booking ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(bookingID)
	if err != nil {
		log.Printf("Invalid booking ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var booking Booking
	err = bookingsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&booking)
	if err != nil {
		log.Printf("Failed to get booking: %v", err)
		return
	}

	log.Printf("Booking retrieved: %s", booking.Title)
}

func handleUpdateBooking(data interface{}) {
	bookingData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid booking data format")
		return
	}

	bookingID := getString(bookingData, "id")
	if bookingID == "" {
		log.Printf("Booking ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(bookingID)
	if err != nil {
		log.Printf("Invalid booking ID format: %v", err)
		return
	}

	updateData := bson.M{
		"updated_at": time.Now(),
	}

	if status := getString(bookingData, "status"); status != "" {
		updateData["status"] = status
	}
	if title := getString(bookingData, "title"); title != "" {
		updateData["title"] = title
	}
	if description := getString(bookingData, "description"); description != "" {
		updateData["description"] = description
	}
	if price := getFloat(bookingData, "price"); price > 0 {
		updateData["price"] = price
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := bookingsCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		log.Printf("Failed to update booking: %v", err)
		return
	}

	log.Printf("Booking updated, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
}

func handleCancelBooking(data interface{}) {
	bookingData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid booking data format")
		return
	}

	bookingID := getString(bookingData, "id")
	if bookingID == "" {
		log.Printf("Booking ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(bookingID)
	if err != nil {
		log.Printf("Invalid booking ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := bookingsCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": bson.M{
			"status":     "cancelled",
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		log.Printf("Failed to cancel booking: %v", err)
		return
	}

	log.Printf("Booking cancelled, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
}

func handleListBookings(data interface{}) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{}
	
	// If user_id is provided, filter by user
	if bookingData, ok := data.(map[string]interface{}); ok {
		if userIDStr := getString(bookingData, "user_id"); userIDStr != "" {
			if userID, err := primitive.ObjectIDFromHex(userIDStr); err == nil {
				filter["user_id"] = userID
			}
		}
		
		// Filter by trip if provided
		if tripIDStr := getString(bookingData, "trip_id"); tripIDStr != "" {
			if tripID, err := primitive.ObjectIDFromHex(tripIDStr); err == nil {
				filter["trip_id"] = tripID
			}
		}
		
		// Filter by type if provided
		if bookingType := getString(bookingData, "type"); bookingType != "" {
			filter["type"] = bookingType
		}
		
		// Filter by status if provided
		if status := getString(bookingData, "status"); status != "" {
			filter["status"] = status
		}
	}

	cursor, err := bookingsCollection.Find(ctx, filter)
	if err != nil {
		log.Printf("Failed to list bookings: %v", err)
		return
	}
	defer cursor.Close(ctx)

	var bookings []Booking
	if err = cursor.All(ctx, &bookings); err != nil {
		log.Printf("Failed to decode bookings: %v", err)
		return
	}

	log.Printf("Listed %d bookings", len(bookings))
}

func handleSearchHotels(data interface{}) {
	searchData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid search data format")
		return
	}

	location := getString(searchData, "location")
	checkIn := getString(searchData, "check_in")
	checkOut := getString(searchData, "check_out")
	guests := getInt(searchData, "guests")

	log.Printf("Searching hotels for location: %s, check-in: %s, check-out: %s, guests: %d", 
		location, checkIn, checkOut, guests)

	// TODO: Integrate with Booking.com API
	// For now, just log the search request
	log.Printf("Hotel search would be performed here with external API")
}

func handleSearchRestaurants(data interface{}) {
	searchData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid search data format")
		return
	}

	location := getString(searchData, "location")
	date := getString(searchData, "date")
	time := getString(searchData, "time")
	guests := getInt(searchData, "guests")

	log.Printf("Searching restaurants for location: %s, date: %s, time: %s, guests: %d", 
		location, date, time, guests)

	// TODO: Integrate with TheFork API
	// For now, just log the search request
	log.Printf("Restaurant search would be performed here with external API")
}

func handleSearchActivities(data interface{}) {
	searchData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid search data format")
		return
	}

	location := getString(searchData, "location")
	date := getString(searchData, "date")
	category := getString(searchData, "category")

	log.Printf("Searching activities for location: %s, date: %s, category: %s", 
		location, date, category)

	// TODO: Integrate with activities/tours API
	// For now, just log the search request
	log.Printf("Activity search would be performed here with external API")
}

// Helper functions
func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

func getFloat(data map[string]interface{}, key string) float64 {
	if val, ok := data[key].(float64); ok {
		return val
	}
	return 0
}

func getInt(data map[string]interface{}, key string) int {
	if val, ok := data[key].(float64); ok {
		return int(val)
	}
	return 0
}
