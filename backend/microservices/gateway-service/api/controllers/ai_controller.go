package controllers

import (
	"net/http"
	"time"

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
	c.JSON(http.StatusOK, gin.H{
		"response": "Mock AI response",
		"timestamp": time.Now(),
	})
}

func (ac *AIController) GenerateItinerary(c *gin.Context) {
	var request models.TripPlanRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request format",
			"details": err.Error(),
		})
		return
	}

	// Mock response for now - in production this would call Ollama AI service
	response := models.TripPlanResponse{
		ID:          "generated-trip-" + time.Now().Format("20060102150405"),
		Destination: request.Destination,
		Duration:    request.Duration,
		TotalBudget: request.BudgetAmount,
		Currency:    request.BudgetCurrency,
		Itinerary: []models.DayPlan{
			{
				Day:   1,
				Date:  request.StartDate,
				Theme: "Arrival and City Center Exploration",
				Activities: []models.PlannedActivity{
					{
						ID:          "activity-1",
						Name:        "City Walking Tour",
						Description: "Explore the historic city center",
						StartTime:   "10:00",
						EndTime:     "12:00",
						Location:    request.Destination + " City Center",
						Category:    "Sightseeing",
						Cost:        25.0,
						Rating:      4.5,
						Tips:        []string{"Wear comfortable shoes", "Bring water"},
					},
					{
						ID:          "activity-2",
						Name:        "Local Cuisine Lunch",
						Description: "Try authentic local food",
						StartTime:   "13:00",
						EndTime:     "14:30",
						Location:    "Traditional Restaurant",
						Category:    "Dining",
						Cost:        35.0,
						Rating:      4.7,
					},
				},
				EstimatedCost: 60.0,
			},
		},
		Recommendations: []models.Recommendation{
			{
				Type:        "restaurant",
				Name:        "Local Bistro",
				Description: "Authentic local cuisine",
				Location:    request.Destination,
				Rating:      4.5,
				PriceLevel:  2,
			},
		},
		GeneratedAt: time.Now(),
	}

	c.JSON(http.StatusOK, response)
}

func (ac *AIController) GetRecommendations(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"recommendations": []models.Recommendation{
			{
				Type:        "attraction",
				Name:        "Famous Monument",
				Description: "Historic landmark",
				Location:    "City Center",
				Rating:      4.8,
				PriceLevel:  1,
			},
		},
	})
}

func (ac *AIController) GetRouteInfo(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"distance": "5.2 km",
		"duration": "45 minutes",
		"transport_options": []gin.H{
			{
				"mode": "walking",
				"duration": "45 minutes",
				"cost": 0,
			},
			{
				"mode": "public_transport",
				"duration": "15 minutes",
				"cost": 2.5,
			},
		},
	})
}
