package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/trip-service/api/models"
	"solo-travellers-backend/microservices/trip-service/api/services"
	"solo-travellers-backend/shared/validation"
)

type DiscoveryController struct {
	discoveryService *services.DiscoveryService
}

func NewDiscoveryController(discoveryService *services.DiscoveryService) *DiscoveryController {
	return &DiscoveryController{discoveryService: discoveryService}
}

// RegisterRoutes mounts the public destination endpoints under /api/v1/discover.
func (dc *DiscoveryController) RegisterRoutes(r *gin.Engine) {
	discover := r.Group("/api/v1/discover")
	discover.GET("/destinations", dc.GetDestinations)
	discover.POST("/search", dc.SearchDestinations)
	discover.GET("/places/:city", dc.GetPlacesByCity)
}

func (dc *DiscoveryController) GetDestinations(c *gin.Context) {
	destinations, err := dc.discoveryService.ListDestinations(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"destinations": destinations})
}

func (dc *DiscoveryController) SearchDestinations(c *gin.Context) {
	var req models.DestinationSearchRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	destinations, err := dc.discoveryService.SearchDestinations(c.Request.Context(), req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"destinations": destinations})
}

func (dc *DiscoveryController) GetPlacesByCity(c *gin.Context) {
	places, err := dc.discoveryService.PlacesByCity(c.Request.Context(), c.Param("city"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"places": places})
}
