package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	FirstName    string `json:"firstName"`
	LastName     string `json:"lastName"`
	Bio          string `json:"bio,omitempty"`
	Location     string `json:"location,omitempty"`
	JoinDate     string `json:"joinDate,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token  string `json:"token"`
	User   User   `json:"user"`
	UserID string `json:"userId"`
}

type RegisterRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type RegisterResponse struct {
	Message string `json:"message"`
	User    User   `json:"user"`
	UserID  string `json:"userId"`
}

func main() {
	// Set up Gin router
	r := gin.Default()

	// Configure CORS
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:4200"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Content-Type", "Authorization", "X-User-ID"}
	r.Use(cors.New(config))

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "gateway-service",
		})
	})

	// Mock user endpoints
	api := r.Group("/api/v1")
	{
		users := api.Group("/users")
		{
			users.POST("/login", handleLogin)
			users.POST("/register", handleRegister)
			users.GET("/profile", handleGetProfile)
			users.PUT("/profile", handleUpdateProfile)
			users.DELETE("/profile", handleDeleteProfile)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gateway service starting on port %s", port)
	log.Fatal(r.Run(":" + port))
}

func handleLogin(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	// Mock login - accept any credentials
	mockUser := User{
		ID:        "1",
		Email:     req.Email,
		FirstName: "Sarah",
		LastName:  "Johnson",
		Bio:       "Passionate solo traveler who loves discovering hidden gems and authentic local experiences.",
		Location:  "San Francisco, CA",
		JoinDate:  "March 2023",
	}

	response := LoginResponse{
		Token:  "jwt-token-12345",
		User:   mockUser,
		UserID: "1",
	}

	c.JSON(http.StatusOK, response)
}

func handleRegister(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	mockUser := User{
		ID:        "1",
		Email:     req.Email,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		JoinDate:  "March 2023",
	}

	response := RegisterResponse{
		Message: "User registered successfully",
		User:    mockUser,
		UserID:  "1",
	}

	c.JSON(http.StatusCreated, response)
}

func handleGetProfile(c *gin.Context) {
	mockUser := User{
		ID:        "1",
		Email:     "sarah.johnson@example.com",
		FirstName: "Sarah",
		LastName:  "Johnson",
		Bio:       "Passionate solo traveler who loves discovering hidden gems and authentic local experiences.",
		Location:  "San Francisco, CA",
		JoinDate:  "March 2023",
	}

	c.JSON(http.StatusOK, mockUser)
}

func handleUpdateProfile(c *gin.Context) {
	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request format"})
		return
	}

	mockUser := User{
		ID:        "1",
		Email:     "sarah.johnson@example.com",
		FirstName: "Sarah",
		LastName:  "Johnson",
		Bio:       "Passionate solo traveler who loves discovering hidden gems and authentic local experiences.",
		Location:  "San Francisco, CA",
		JoinDate:  "March 2023",
	}

	// Apply updates
	if firstName, ok := updates["firstName"].(string); ok {
		mockUser.FirstName = firstName
	}
	if lastName, ok := updates["lastName"].(string); ok {
		mockUser.LastName = lastName
	}
	if bio, ok := updates["bio"].(string); ok {
		mockUser.Bio = bio
	}
	if location, ok := updates["location"].(string); ok {
		mockUser.Location = location
	}

	c.JSON(http.StatusOK, mockUser)
}

func handleDeleteProfile(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Profile deleted successfully"})
}
