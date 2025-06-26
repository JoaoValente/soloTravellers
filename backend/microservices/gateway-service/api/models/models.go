package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user in the system
type User struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email       string             `bson:"email" json:"email"`
	Username    string             `bson:"username" json:"username"`
	Password    string             `bson:"password" json:"-"`
	FirstName   string             `bson:"first_name" json:"first_name"`
	LastName    string             `bson:"last_name" json:"last_name"`
	DateOfBirth time.Time          `bson:"date_of_birth" json:"date_of_birth"`
	Country     string             `bson:"country" json:"country"`
	Interests   []string           `bson:"interests" json:"interests"`
	Avatar      string             `bson:"avatar" json:"avatar"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// Trip represents a travel itinerary
type Trip struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"user_id" json:"user_id"`
	Title       string             `bson:"title" json:"title"`
	Destination string             `bson:"destination" json:"destination"`
	StartDate   time.Time          `bson:"start_date" json:"start_date"`
	EndDate     time.Time          `bson:"end_date" json:"end_date"`
	Budget      float64            `bson:"budget" json:"budget"`
	Currency    string             `bson:"currency" json:"currency"`
	Itinerary   []ItineraryItem    `bson:"itinerary" json:"itinerary"`
	Status      string             `bson:"status" json:"status"` // planning, confirmed, completed
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// ItineraryItem represents a single item in a trip itinerary
type ItineraryItem struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Day         int                `bson:"day" json:"day"`
	Time        string             `bson:"time" json:"time"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	Location    Location           `bson:"location" json:"location"`
	Category    string             `bson:"category" json:"category"` // attraction, restaurant, hotel, transport
	Cost        float64            `bson:"cost" json:"cost"`
	Duration    int                `bson:"duration" json:"duration"` // in minutes
	BookingInfo BookingInfo        `bson:"booking_info,omitempty" json:"booking_info,omitempty"`
}

// Location represents geographical coordinates and address
type Location struct {
	Address     string  `bson:"address" json:"address"`
	City        string  `bson:"city" json:"city"`
	Country     string  `bson:"country" json:"country"`
	Latitude    float64 `bson:"latitude" json:"latitude"`
	Longitude   float64 `bson:"longitude" json:"longitude"`
	PlaceID     string  `bson:"place_id" json:"place_id"`
}

// BookingInfo represents booking details for hotels and restaurants
type BookingInfo struct {
	BookingID     string    `bson:"booking_id" json:"booking_id"`
	ProviderID    string    `bson:"provider_id" json:"provider_id"`
	Provider      string    `bson:"provider" json:"provider"` // booking.com, thefork
	Status        string    `bson:"status" json:"status"`     // pending, confirmed, cancelled
	ConfirmationNumber string `bson:"confirmation_number" json:"confirmation_number"`
	BookedAt      time.Time `bson:"booked_at" json:"booked_at"`
}

// Booking represents a hotel or restaurant booking
type Booking struct {
	ID               primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID           primitive.ObjectID `bson:"user_id" json:"user_id"`
	TripID           primitive.ObjectID `bson:"trip_id,omitempty" json:"trip_id,omitempty"`
	Type             string             `bson:"type" json:"type"` // hotel, restaurant
	ProviderID       string             `bson:"provider_id" json:"provider_id"`
	Provider         string             `bson:"provider" json:"provider"`
	Name             string             `bson:"name" json:"name"`
	Location         Location           `bson:"location" json:"location"`
	CheckIn          time.Time          `bson:"check_in,omitempty" json:"check_in,omitempty"`
	CheckOut         time.Time          `bson:"check_out,omitempty" json:"check_out,omitempty"`
	ReservationTime  time.Time          `bson:"reservation_time,omitempty" json:"reservation_time,omitempty"`
	Guests           int                `bson:"guests" json:"guests"`
	TotalCost        float64            `bson:"total_cost" json:"total_cost"`
	Currency         string             `bson:"currency" json:"currency"`
	Status           string             `bson:"status" json:"status"`
	ConfirmationNumber string           `bson:"confirmation_number" json:"confirmation_number"`
	CreatedAt        time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt        time.Time          `bson:"updated_at" json:"updated_at"`
}

// AIRequest represents a request to the AI service
type AIRequest struct {
	Type    string                 `json:"type"` // chat, itinerary, recommendations, route
	Payload map[string]interface{} `json:"payload"`
}

// AIResponse represents a response from the AI service
type AIResponse struct {
	Type     string      `json:"type"`
	Data     interface{} `json:"data"`
	Success  bool        `json:"success"`
	Message  string      `json:"message,omitempty"`
	Error    string      `json:"error,omitempty"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`    // user, assistant
	Content string `json:"content"`
}

// ItineraryRequest represents a request to generate an itinerary
type ItineraryRequest struct {
	Destination string   `json:"destination"`
	Days        int      `json:"days"`
	Budget      string   `json:"budget"`
	Interests   []string `json:"interests"`
}

// RecommendationsRequest represents a request for place recommendations
type RecommendationsRequest struct {
	City       string   `json:"city"`
	Categories []string `json:"categories"`
	Budget     string   `json:"budget"`
}

// RouteInfoRequest represents a request for route information
type RouteInfoRequest struct {
	Origin      Location `json:"origin"`
	Destination Location `json:"destination"`
	TravelMode  string   `json:"travel_mode"` // walking, driving, transit
}
