package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/shared/rabbitmq"
)

type UserController struct {
	rabbitClient *rabbitmq.RabbitMQClient
}

func NewUserController(rabbitClient *rabbitmq.RabbitMQClient) *UserController {
	return &UserController{
		rabbitClient: rabbitClient,
	}
}

func (uc *UserController) Register(c *gin.Context) {
	var userRequest struct {
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=6"`
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
		DateOfBirth string `json:"date_of_birth,omitempty"`
		Country   string `json:"country,omitempty"`
	}

	if err := c.ShouldBindJSON(&userRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userData := map[string]interface{}{
		"email":         userRequest.Email,
		"password":      userRequest.Password,
		"first_name":    userRequest.FirstName,
		"last_name":     userRequest.LastName,
		"date_of_birth": userRequest.DateOfBirth,
		"country":       userRequest.Country,
		"created_at":    time.Now(),
	}

	message := rabbitmq.Message{
		Type:    "user_register",
		Payload: userData,
	}

	if err := uc.rabbitClient.PublishMessage("user_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process registration"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registration initiated",
	})
}

func (uc *UserController) Login(c *gin.Context) {
	var loginRequest struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "user_login",
		Payload: loginRequest,
	}

	if err := uc.rabbitClient.PublishMessage("user_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process login"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login request sent",
	})
}

func (uc *UserController) GetProfile(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type:    "user_get_profile",
		Payload: map[string]string{"user_id": userID},
	}

	if err := uc.rabbitClient.PublishMessage("user_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile request sent"})
}

func (uc *UserController) UpdateProfile(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	updateData["user_id"] = userID
	updateData["updated_at"] = time.Now()

	message := rabbitmq.Message{
		Type:    "user_update_profile",
		Payload: updateData,
	}

	if err := uc.rabbitClient.PublishMessage("user_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile update initiated"})
}

func (uc *UserController) DeleteProfile(c *gin.Context) {
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return
	}

	message := rabbitmq.Message{
		Type: "user_delete_profile",
		Payload: map[string]string{"user_id": userID},
	}

	if err := uc.rabbitClient.PublishMessage("user_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete profile"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile deletion initiated"})
}
