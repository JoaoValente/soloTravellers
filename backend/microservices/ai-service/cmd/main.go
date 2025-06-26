package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rabbitmq/amqp091-go"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	mongoClient "solo-travellers-backend/shared/mongodb"
	rabbitClient "solo-travellers-backend/shared/rabbitmq"
)

type ChatMessage struct {
	ID        primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID    primitive.ObjectID `json:"user_id" bson:"user_id"`
	TripID    primitive.ObjectID `json:"trip_id" bson:"trip_id,omitempty"`
	Message   string             `json:"message" bson:"message"`
	Response  string             `json:"response" bson:"response"`
	Type      string             `json:"type" bson:"type"` // trip_planning, recommendations, general
	Context   map[string]interface{} `json:"context" bson:"context"`
	CreatedAt time.Time          `json:"created_at" bson:"created_at"`
}

type TripSuggestion struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID      primitive.ObjectID `json:"user_id" bson:"user_id"`
	Destination string             `json:"destination" bson:"destination"`
	Duration    int                `json:"duration" bson:"duration"` // days
	Budget      float64            `json:"budget" bson:"budget"`
	Interests   []string           `json:"interests" bson:"interests"`
	Itinerary   []ItineraryItem    `json:"itinerary" bson:"itinerary"`
	Reasoning   string             `json:"reasoning" bson:"reasoning"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
}

type ItineraryItem struct {
	Day         int     `json:"day" bson:"day"`
	Time        string  `json:"time" bson:"time"`
	Activity    string  `json:"activity" bson:"activity"`
	Location    string  `json:"location" bson:"location"`
	Duration    int     `json:"duration" bson:"duration"` // minutes
	Cost        float64 `json:"cost" bson:"cost"`
	Description string  `json:"description" bson:"description"`
}

type AIMessage struct {
	Action string      `json:"action"`
	Data   interface{} `json:"data"`
}

var (
	mongoDb               *mongo.Database
	rabbitConn            *amqp091.Connection
	rabbitCh              *amqp091.Channel
	chatCollection        *mongo.Collection
	suggestionsCollection *mongo.Collection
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

	chatCollection = mongoDb.Collection("chat_messages")
	suggestionsCollection = mongoDb.Collection("trip_suggestions")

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
	go consumeAIMessages()

	// Setup Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.Default())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "ai-service"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8084"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("AI service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down AI service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("AI service stopped")
}

func consumeAIMessages() {
	// Declare queue
	q, err := rabbitCh.QueueDeclare(
		"ai_queue", // name
		true,       // durable
		false,      // delete when unused
		false,      // exclusive
		false,      // no-wait
		nil,        // arguments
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

	log.Println("Waiting for AI messages...")

	for msg := range msgs {
		var aiMsg AIMessage
		if err := json.Unmarshal(msg.Body, &aiMsg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		log.Printf("Received AI message: %s", aiMsg.Action)

		switch aiMsg.Action {
		case "chat_message":
			handleChatMessage(aiMsg.Data)
		case "generate_itinerary":
			handleGenerateItinerary(aiMsg.Data)
		case "get_recommendations":
			handleGetRecommendations(aiMsg.Data)
		case "analyze_preferences":
			handleAnalyzePreferences(aiMsg.Data)
		case "optimize_trip":
			handleOptimizeTrip(aiMsg.Data)
		default:
			log.Printf("Unknown action: %s", aiMsg.Action)
		}
	}
}

func handleChatMessage(data interface{}) {
	chatData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid chat data format")
		return
	}

	userIDStr := getString(chatData, "user_id")
	if userIDStr == "" {
		log.Printf("User ID is required")
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	message := getString(chatData, "message")
	if message == "" {
		log.Printf("Message is required")
		return
	}

	// Generate AI response (placeholder - would integrate with OpenAI/ChatGPT)
	response := generateAIResponse(message, chatData)

	chatMessage := ChatMessage{
		UserID:    userID,
		Message:   message,
		Response:  response,
		Type:      getString(chatData, "type"),
		CreatedAt: time.Now(),
	}

	// Parse trip ID if provided
	if tripIDStr := getString(chatData, "trip_id"); tripIDStr != "" {
		if tripID, err := primitive.ObjectIDFromHex(tripIDStr); err == nil {
			chatMessage.TripID = tripID
		}
	}

	// Parse context if provided
	if context, ok := chatData["context"].(map[string]interface{}); ok {
		chatMessage.Context = context
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := chatCollection.InsertOne(ctx, chatMessage)
	if err != nil {
		log.Printf("Failed to save chat message: %v", err)
		return
	}

	log.Printf("Chat message saved with ID: %v", result.InsertedID)
}

func handleGenerateItinerary(data interface{}) {
	itineraryData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid itinerary data format")
		return
	}

	userIDStr := getString(itineraryData, "user_id")
	if userIDStr == "" {
		log.Printf("User ID is required")
		return
	}

	userID, err := primitive.ObjectIDFromHex(userIDStr)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	destination := getString(itineraryData, "destination")
	duration := getInt(itineraryData, "duration")
	budget := getFloat(itineraryData, "budget")

	// Parse interests
	var interests []string
	if interestsList, ok := itineraryData["interests"].([]interface{}); ok {
		for _, interest := range interestsList {
			if str, ok := interest.(string); ok {
				interests = append(interests, str)
			}
		}
	}

	// Generate itinerary (placeholder - would use AI to generate actual itinerary)
	itinerary := generateItinerary(destination, duration, budget, interests)
	reasoning := generateItineraryReasoning(destination, duration, budget, interests)

	suggestion := TripSuggestion{
		UserID:      userID,
		Destination: destination,
		Duration:    duration,
		Budget:      budget,
		Interests:   interests,
		Itinerary:   itinerary,
		Reasoning:   reasoning,
		CreatedAt:   time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := suggestionsCollection.InsertOne(ctx, suggestion)
	if err != nil {
		log.Printf("Failed to save trip suggestion: %v", err)
		return
	}

	log.Printf("Trip suggestion generated with ID: %v", result.InsertedID)
}

func handleGetRecommendations(data interface{}) {
	recData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid recommendation data format")
		return
	}

	location := getString(recData, "location")
	category := getString(recData, "category") // restaurants, activities, attractions
	budget := getString(recData, "budget")    // low, medium, high

	log.Printf("Getting recommendations for location: %s, category: %s, budget: %s", 
		location, category, budget)

	// TODO: Integrate with recommendation APIs and AI
	// For now, just log the request
	recommendations := generateRecommendations(location, category, budget)
	log.Printf("Generated %d recommendations", len(recommendations))
}

func handleAnalyzePreferences(data interface{}) {
	prefData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid preference data format")
		return
	}

	userIDStr := getString(prefData, "user_id")
	if userIDStr == "" {
		log.Printf("User ID is required")
		return
	}

	log.Printf("Analyzing preferences for user: %s", userIDStr)

	// TODO: Analyze user's past trips, bookings, and preferences
	// For now, just log the request
	log.Printf("Preference analysis would be performed here")
}

func handleOptimizeTrip(data interface{}) {
	tripData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid trip data format")
		return
	}

	tripIDStr := getString(tripData, "trip_id")
	if tripIDStr == "" {
		log.Printf("Trip ID is required")
		return
	}

	log.Printf("Optimizing trip: %s", tripIDStr)

	// TODO: Optimize trip itinerary based on location, time, budget, and preferences
	// For now, just log the request
	log.Printf("Trip optimization would be performed here")
}

// AI Helper Functions (Placeholders - would integrate with actual AI services)

func generateAIResponse(message string, context map[string]interface{}) string {
	// Placeholder AI response generation
	// In production, this would integrate with OpenAI API or similar
	
	if contains(message, []string{"hotel", "accommodation", "stay"}) {
		return "I can help you find great accommodations! What destination are you considering and what's your budget range?"
	}
	
	if contains(message, []string{"restaurant", "food", "dining"}) {
		return "I'd love to help you discover amazing local cuisine! What type of food are you interested in and which city will you be visiting?"
	}
	
	if contains(message, []string{"itinerary", "plan", "schedule"}) {
		return "I can create a personalized itinerary for you! Please share your destination, travel dates, interests, and budget preferences."
	}
	
	if contains(message, []string{"budget", "cost", "price"}) {
		return "I can help you plan within your budget! What's your destination and estimated budget range for the trip?"
	}
	
	return "I'm here to help you plan your perfect solo travel experience! I can assist with itinerary planning, finding accommodations, restaurants, activities, and optimizing your travel budget. What would you like to know?"
}

func generateItinerary(destination string, duration int, budget float64, interests []string) []ItineraryItem {
	// Placeholder itinerary generation
	// In production, this would use AI to generate a comprehensive itinerary
	
	var itinerary []ItineraryItem
	
	for day := 1; day <= duration; day++ {
		// Morning activity
		itinerary = append(itinerary, ItineraryItem{
			Day:         day,
			Time:        "09:00",
			Activity:    "Explore local attractions",
			Location:    destination,
			Duration:    180, // 3 hours
			Cost:        budget * 0.1,
			Description: "Discover the main attractions and landmarks",
		})
		
		// Lunch
		itinerary = append(itinerary, ItineraryItem{
			Day:         day,
			Time:        "12:30",
			Activity:    "Local cuisine lunch",
			Location:    destination,
			Duration:    90, // 1.5 hours
			Cost:        budget * 0.05,
			Description: "Try authentic local food",
		})
		
		// Afternoon activity
		itinerary = append(itinerary, ItineraryItem{
			Day:         day,
			Time:        "15:00",
			Activity:    "Cultural experience",
			Location:    destination,
			Duration:    120, // 2 hours
			Cost:        budget * 0.08,
			Description: "Immerse in local culture and traditions",
		})
	}
	
	return itinerary
}

func generateItineraryReasoning(destination string, duration int, budget float64, interests []string) string {
	return "This itinerary is designed to provide a balanced mix of cultural experiences, local cuisine, and must-see attractions while staying within your specified budget. The schedule allows for flexibility and spontaneous discoveries."
}

func generateRecommendations(location, category, budget string) []string {
	// Placeholder recommendations
	// In production, this would query various APIs and use AI to curate recommendations
	
	recommendations := []string{
		"Highly rated local experience in " + location,
		"Budget-friendly " + category + " option",
		"Popular choice among solo travelers",
		"Unique local experience worth trying",
		"Great value for money recommendation",
	}
	
	return recommendations
}

func contains(text string, keywords []string) bool {
	lowerText := strings.ToLower(text)
	for _, keyword := range keywords {
		if strings.Contains(lowerText, strings.ToLower(keyword)) {
			return true
		}
	}
	return false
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
