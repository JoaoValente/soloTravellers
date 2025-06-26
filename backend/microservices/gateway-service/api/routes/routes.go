package routes

import (
	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/gateway-service/api/controllers"
	"solo-travellers-backend/shared/rabbitmq"
)

func SetupRoutes(r *gin.Engine, rabbitClient *rabbitmq.RabbitMQClient) {
	// Initialize controllers
	userController := controllers.NewUserController(rabbitClient)
	tripController := controllers.NewTripController(rabbitClient)
	bookingController := controllers.NewBookingController(rabbitClient)
	aiController := controllers.NewAIController(rabbitClient)

	api := r.Group("/api/v1")
	{
		// User routes
		users := api.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)
			users.GET("/profile", userController.GetProfile)
			users.PUT("/profile", userController.UpdateProfile)
			users.DELETE("/profile", userController.DeleteProfile)
		}

		// Trip routes
		trips := api.Group("/trips")
		{
			trips.POST("/", tripController.CreateTrip)
			trips.GET("/", tripController.GetTrips)
			trips.GET("/:id", tripController.GetTrip)
			trips.PUT("/:id", tripController.UpdateTrip)
			trips.DELETE("/:id", tripController.DeleteTrip)
			trips.POST("/:id/itinerary", tripController.AddItineraryItem)
			trips.DELETE("/:id/itinerary/:itemId", tripController.RemoveItineraryItem)
		}

		// Booking routes
		bookings := api.Group("/bookings")
		{
			bookings.POST("/hotels", bookingController.BookHotel)
			bookings.POST("/restaurants", bookingController.BookRestaurant)
			bookings.GET("/", bookingController.GetBookings)
			bookings.GET("/:id", bookingController.GetBooking)
			bookings.DELETE("/:id", bookingController.CancelBooking)
		}

		// AI routes
		ai := api.Group("/ai")
		{
			ai.POST("/chat", aiController.Chat)
			ai.POST("/generate-itinerary", aiController.GenerateItinerary)
			ai.POST("/get-recommendations", aiController.GetRecommendations)
			ai.POST("/get-route-info", aiController.GetRouteInfo)
		}

		// Discovery routes
		discovery := api.Group("/discover")
		{
			discovery.GET("/destinations", tripController.GetDestinations)
			discovery.GET("/places/:city", tripController.GetPlacesByCity)
			discovery.POST("/search", tripController.SearchDestinations)
		}
	}
}
