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

type User struct {
	ID          primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	Username    string             `json:"username" bson:"username"`
	Email       string             `json:"email" bson:"email"`
	FirstName   string             `json:"first_name" bson:"first_name"`
	LastName    string             `json:"last_name" bson:"last_name"`
	Avatar      string             `json:"avatar" bson:"avatar"`
	Bio         string             `json:"bio" bson:"bio"`
	Interests   []string           `json:"interests" bson:"interests"`
	Location    string             `json:"location" bson:"location"`
	Age         int                `json:"age" bson:"age"`
	IsActive    bool               `json:"is_active" bson:"is_active"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at" bson:"updated_at"`
}

type UserMessage struct {
	Action string      `json:"action"`
	Data   interface{} `json:"data"`
}

var (
	mongoDb     *mongo.Database
	rabbitConn  *amqp091.Connection
	rabbitCh    *amqp091.Channel
	usersCollection *mongo.Collection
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

	usersCollection = mongoDb.Collection("users")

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
	go consumeUserMessages()

	// Setup Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.Default())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy", "service": "user-service"})
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("User service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down user service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("User service stopped")
}

func consumeUserMessages() {
	// Declare queue
	q, err := rabbitCh.QueueDeclare(
		"user_queue", // name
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

	log.Println("Waiting for user messages...")

	for msg := range msgs {
		var userMsg UserMessage
		if err := json.Unmarshal(msg.Body, &userMsg); err != nil {
			log.Printf("Error unmarshaling message: %v", err)
			continue
		}

		log.Printf("Received user message: %s", userMsg.Action)

		switch userMsg.Action {
		case "create_user":
			handleCreateUser(userMsg.Data)
		case "get_user":
			handleGetUser(userMsg.Data)
		case "update_user":
			handleUpdateUser(userMsg.Data)
		case "delete_user":
			handleDeleteUser(userMsg.Data)
		case "list_users":
			handleListUsers(userMsg.Data)
		default:
			log.Printf("Unknown action: %s", userMsg.Action)
		}
	}
}

func handleCreateUser(data interface{}) {
	userData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid user data format")
		return
	}

	user := User{
		Username:  getString(userData, "username"),
		Email:     getString(userData, "email"),
		FirstName: getString(userData, "first_name"),
		LastName:  getString(userData, "last_name"),
		Avatar:    getString(userData, "avatar"),
		Bio:       getString(userData, "bio"),
		Location:  getString(userData, "location"),
		Age:       getInt(userData, "age"),
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if interests, ok := userData["interests"].([]interface{}); ok {
		for _, interest := range interests {
			if str, ok := interest.(string); ok {
				user.Interests = append(user.Interests, str)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := usersCollection.InsertOne(ctx, user)
	if err != nil {
		log.Printf("Failed to create user: %v", err)
		return
	}

	log.Printf("User created with ID: %v", result.InsertedID)
}

func handleGetUser(data interface{}) {
	userData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid user data format")
		return
	}

	userID := getString(userData, "id")
	if userID == "" {
		log.Printf("User ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var user User
	err = usersCollection.FindOne(ctx, bson.M{"_id": objID}).Decode(&user)
	if err != nil {
		log.Printf("Failed to get user: %v", err)
		return
	}

	log.Printf("User retrieved: %s", user.Username)
}

func handleUpdateUser(data interface{}) {
	userData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid user data format")
		return
	}

	userID := getString(userData, "id")
	if userID == "" {
		log.Printf("User ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	updateData := bson.M{
		"updated_at": time.Now(),
	}

	if username := getString(userData, "username"); username != "" {
		updateData["username"] = username
	}
	if email := getString(userData, "email"); email != "" {
		updateData["email"] = email
	}
	if firstName := getString(userData, "first_name"); firstName != "" {
		updateData["first_name"] = firstName
	}
	if lastName := getString(userData, "last_name"); lastName != "" {
		updateData["last_name"] = lastName
	}
	if bio := getString(userData, "bio"); bio != "" {
		updateData["bio"] = bio
	}
	if location := getString(userData, "location"); location != "" {
		updateData["location"] = location
	}
	if age := getInt(userData, "age"); age > 0 {
		updateData["age"] = age
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := usersCollection.UpdateOne(
		ctx,
		bson.M{"_id": objID},
		bson.M{"$set": updateData},
	)
	if err != nil {
		log.Printf("Failed to update user: %v", err)
		return
	}

	log.Printf("User updated, matched: %d, modified: %d", result.MatchedCount, result.ModifiedCount)
}

func handleDeleteUser(data interface{}) {
	userData, ok := data.(map[string]interface{})
	if !ok {
		log.Printf("Invalid user data format")
		return
	}

	userID := getString(userData, "id")
	if userID == "" {
		log.Printf("User ID is required")
		return
	}

	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		log.Printf("Invalid user ID format: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	result, err := usersCollection.DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		log.Printf("Failed to delete user: %v", err)
		return
	}

	log.Printf("User deleted, count: %d", result.DeletedCount)
}

func handleListUsers(data interface{}) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := usersCollection.Find(ctx, bson.M{})
	if err != nil {
		log.Printf("Failed to list users: %v", err)
		return
	}
	defer cursor.Close(ctx)

	var users []User
	if err = cursor.All(ctx, &users); err != nil {
		log.Printf("Failed to decode users: %v", err)
		return
	}

	log.Printf("Listed %d users", len(users))
}

// Helper functions
func getString(data map[string]interface{}, key string) string {
	if val, ok := data[key].(string); ok {
		return val
	}
	return ""
}

func getInt(data map[string]interface{}, key string) int {
	if val, ok := data[key].(float64); ok {
		return int(val)
	}
	return 0
}
