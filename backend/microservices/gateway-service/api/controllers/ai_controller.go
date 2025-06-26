package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/gateway-service/api/models"
	"solo-travellers-backend/shared/rabbitmq"
)

type AIController struct {
	rabbitClient *rabbitmq.RabbitMQClient
}

func NewAIController(rabbitClient *rabbitmq.RabbitMQClient) *AIController {
	return &AIController{
		rabbitClient: rabbitClient,
	}
}

func (ac *AIController) Chat(c *gin.Context) {
	var chatRequest struct {
		Messages []models.ChatMessage `json:"messages"`
		Context  string               `json:"context"`
	}

	if err := c.ShouldBindJSON(&chatRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "ai_chat",
		Payload: chatRequest,
	}

	if err := ac.rabbitClient.PublishMessage("ai_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process chat request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Chat request sent to AI service"})
}

func (ac *AIController) GenerateItinerary(c *gin.Context) {
	var itineraryRequest models.ItineraryRequest
	if err := c.ShouldBindJSON(&itineraryRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "ai_generate_itinerary",
		Payload: itineraryRequest,
	}

	if err := ac.rabbitClient.PublishMessage("ai_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process itinerary generation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Itinerary generation request sent to AI service"})
}

func (ac *AIController) GetRecommendations(c *gin.Context) {
	var recommendationsRequest models.RecommendationsRequest
	if err := c.ShouldBindJSON(&recommendationsRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "ai_get_recommendations",
		Payload: recommendationsRequest,
	}

	if err := ac.rabbitClient.PublishMessage("ai_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process recommendations request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Recommendations request sent to AI service"})
}

func (ac *AIController) GetRouteInfo(c *gin.Context) {
	var routeRequest models.RouteInfoRequest
	if err := c.ShouldBindJSON(&routeRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message := rabbitmq.Message{
		Type:    "ai_get_route_info",
		Payload: routeRequest,
	}

	if err := ac.rabbitClient.PublishMessage("ai_queue", message); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to process route info request"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Route info request sent to AI service"})
}
