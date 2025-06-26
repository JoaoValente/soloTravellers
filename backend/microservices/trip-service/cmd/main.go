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

type Trip struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID       primitive.ObjectID `json:"user_id" bson:"user_id"`
	Title        string             `json:"title" bson:"title"`
	Description  string             `json:"description" bson:"description"`
	Destination  string             `json:"destination" bson:"destination"`
	StartDate    time.Time          `json:"start_date" bson:"start_date"`
	EndDate      time.Time          `json:"end_date" bson:"end_date"`
	Budget       float64            `json:"budget" bson:"budget"`
	Status       string             `json:"status" bson:"status"` // planning, active, completed, cancelled
	Itinerary    []ItineraryItem    `json:"itinerary" bson:"itinerary"`
	Participants []primitive.ObjectID `json:"participants" bson:"participants"`
	IsPublic     bool               `json:"is_public" bson:"is_public"`
	Tags         []string           `json:"tags" bson:"tags"`
	CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at" bson:"updated_at"`
}

type ItineraryItem struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Day         int                `json:"day" bson:"day"`
	Time        string             `json:"time" bson:"time"`
	Activity    string             `json:"activity" bson:"activity"`
	Location    string             `json:"location" bson:"location"`
	Duration    int                `json:"duration" bson:"duration"` // in minutes
	Cost        float64            `json:"cost" bson:"cost"`
	Notes       string             `json:"notes" bson:"notes"`
	Bookings    []string           `json:"bookings" bson:"bookings"` // booking IDs
}

type TripMessage struct {
	Action string      `json:"action"`
	Data   interface{} `json:"data"`
}

var (
	mongoDb         *mongo.Database
	rabbitConn      *amqp091.Connection
	rabbitCh        *amqp091.Channel
	tripsCollection *mongo.Collection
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

	tripsCollection = mongoDb.Collection("trips")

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
	go consumeTripMessages()

	// Setup Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.Default())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "trip-service"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8082"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Trip service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down trip service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Trip service stopped")
}

func consumeTripMessages() {
	// Declare queue
	q, err := rabbitCh.QueueDeclare(
		"trip_queue", // name
		true,         // durable
		false,        // delete when unused
		false,        // exclusive
		false,        // no-wait
		nil,          // arguments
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

	log.Println("Waiting for trip messages...")

	for msg := range msgs {
		var tripMsg TripMessage
		if err := json.Unmarshal(msg.Body, &tripMsg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		log.Printf("Received trip message: %s", tripMsg.Action)

		switch tripMsg.Action {
		case "create_trip":
			handleCreateTrip(tripMsg.Data)
		case "get_trip":
			handleGetTrip(tripMsg.Data)
		case "update_trip":
			handleUpdateTrip(tripMsg.Data)
		case "delete_trip":
			handleDeleteTrip(tripMsg.Data)
		case "list_trips":
			handleListTrips(tripMsg.Data)
		case "search_trips":
			handleSearchTrips(tripMsg.Data)
		case "join_trip":
			handleJoinTrip(tripMsg.Data)
		case "leave_trip":
			handleLeaveTrip(tripMsg.Data)
		default:
			log.Printf("Unknown action: %s", tripMsg.Action)
		}
	}
}

func handleCreateTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	userIDStr := getString(tripData, "user_id")
	if userIDStr == "" {
		log.Printf("User ID is required")
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	trip := Trip{
		UserID:      userID,
		Title:       getString(tripData, "title"),
		Description: getString(tripData, "description"),
		Destination: getString(tripData, "destination"),
		Budget:      getFloat(tripData, "budget"),
		Status:      "planning",
		IsPublic:    getBool(tripData, "is_public"),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	// Parse dates
	if startDateStr := getString(tripData, "start_date"); startDateStr != "" {
		if startDate, err := time.Parse(time.RFC3339, startDateStr); err == nil {
			trip.StartDate = startDate
		}
	}
	if endDateStr := getString(tripData, "end_date"); endDateStr != "" {
		if endDate, err := time.Parse(time.RFC3339, endDateStr); err == nil {
			trip.EndDate = endDate
		}
	}

	// Parse tags
	if tags, ok := tripData["tags"].([]interface{}); ok {
		for _, tag := range tags {
			if str, ok := tag.(string); ok {
				trip.Tags = append(trip.Tags, str)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tripsCollection.InsertOne(ctx, trip)
	if err != nil {
		log.Printf("Failed to create trip: %v", err)
		return
	}

	log.Printf("Trip created with ID: %v", result.InsertedID)
}

func handleGetTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripID := getString(tripData, "id")
	if tripID == "" {
		log.Printf("Trip ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		log.Printf("Invalid trip ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var trip Trip
	err = tripsCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&trip)
	if err != nil {
		log.Printf("Failed to get trip: %v", err)
		return
	}

	log.Printf("Trip retrieved: %s", trip.Title)
}

func handleUpdateTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripID := getString(tripData, "id")
	if tripID == "" {
		log.Printf("Trip ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		log.Printf("Invalid trip ID format: %v", err)
		return
	}

	updateData := bson.M{
		"updated_at": time.Now(),
	}

	if title := getString(tripData, "title"); title != "" {
		updateData["title"] = title
	}
	if description := getString(tripData, "description"); description != "" {
		updateData["description"] = description
	}
	if destination := getString(tripData, "destination"); destination != "" {
		updateData["destination"] = destination
	}
	if budget := getFloat(tripData, "budget"); budget > 0 {
		updateData["budget"] = budget
	}
	if status := getString(tripData, "status"); status != "" {
		updateData["status"] = status
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tripsCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		log.Printf("Failed to update trip: %v", err)
		return
	}

	log.Printf("Trip updated, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
}

func handleDeleteTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripID := getString(tripData, "id")
	if tripID == "" {
		log.Printf("Trip ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		log.Printf("Invalid trip ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tripsCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		log.Printf("Failed to delete trip: %v", err)
		return
	}

	log.Printf("Trip deleted, count: %d", result.DeletedCount)
}

func handleListTrips(data interface{}) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{}
	
	// If user_id is provided, filter by user
	if tripData, ok := data.(map[string]interface{}); ok {
		if userIDStr := getString(tripData, "user_id"); userIDStr != "" {
			if userID, err := primitive.ObjectIDFromHex(userIDStr); err == nil {
				filter["user_id"] = userID
			}
		}
		
		// Filter by public trips if requested
		if getBool(tripData, "public_only") {
			filter["is_public"] = true
		}
	}

	cursor, err := tripsCollection.Find(ctx, filter)
	if err != nil {
		log.Printf("Failed to list trips: %v", err)
		return
	}
	defer cursor.Close(ctx)

	var trips []Trip
	if err = cursor.All(ctx, &trips); err != nil {
		log.Printf("Failed to decode trips: %v", err)
		return
	}

	log.Printf("Listed %d trips", len(trips))
}

func handleSearchTrips(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"is_public": true}

	// Search by destination
	if destination := getString(tripData, "destination"); destination != "" {
		filter["destination"] = bson.M{"$regex": destination, "$options": "i"}
	}

	// Search by tags
	if tags, ok := tripData["tags"].([]interface{}); ok && len(tags) > 0 {
		var tagStrings []string
		for _, tag := range tags {
			if str, ok := tag.(string); ok {
				tagStrings = append(tagStrings, str)
			}
		}
		if len(tagStrings) > 0 {
			filter["tags"] = bson.M{"$in": tagStrings}
		}
	}

	cursor, err := tripsCollection.Find(ctx, filter)
	if err != nil {
		log.Printf("Failed to search trips: %v", err)
		return
	}
	defer cursor.Close(ctx)

	var trips []Trip
	if err = cursor.All(ctx, &trips); err != nil {
		log.Printf("Failed to decode trips: %v", err)
		return
	}

	log.Printf("Found %d trips matching search criteria", len(trips))
}

func handleJoinTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripID := getString(tripData, "trip_id")
	userID := getString(tripData, "user_id")

	if tripID == "" || userID == "" {
		log.Printf("Trip ID and User ID are required")
		return
	}

	tripObjID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		log.Printf("Invalid trip ID format: %v", err)
		return
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tripsCollection.UpdateOne(
		ctx,
		bson.M{"_id": tripObjID},
		bson.M{"$addToSet": bson.M{"participants": userObjID}},
	)
	if err != nil {
		log.Printf("Failed to join trip: %v", err)
		return
	}

	log.Printf("User joined trip, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
}

func handleLeaveTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripID := getString(tripData, "trip_id")
	userID := getString(tripData, "user_id")

	if tripID == "" || userID == "" {
		log.Printf("Trip ID and User ID are required")
		return
	}

	tripObjID, err := primitive.ObjectIDFromHex(tripID)
	if err != nil {
		log.Printf("Invalid trip ID format: %v", err)
		return
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := tripsCollection.UpdateOne(
		ctx,
		bson.M{"_id": tripObjID},
		bson.M{"$pull": bson.M{"participants": userObjID}},
	)
	if err != nil {
		log.Printf("Failed to leave trip: %v", err)
		return
	}

	log.Printf("User left trip, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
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

func getBool(data map[string]interface{}, key string) bool {
	if val, ok := data[key].(bool); ok {
		return val
	}
	return false
}
