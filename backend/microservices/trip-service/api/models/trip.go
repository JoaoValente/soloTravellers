package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Trip represents a travel itinerary
type Trip struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"user_id" json:"user_id"`
	Title       string             `bson:"title" json:"title"`
	Description string             `bson:"description" json:"description"`
	Destination string             `bson:"destination" json:"destination"`
	StartDate   time.Time          `bson:"start_date" json:"start_date"`
	EndDate     time.Time          `bson:"end_date" json:"end_date"`
	Budget      float64            `bson:"budget" json:"budget"`
	Currency    string             `bson:"currency" json:"currency"`
	Itinerary   []ItineraryItem    `bson:"itinerary" json:"itinerary"`
	Status      string             `bson:"status" json:"status"` // planning, confirmed, completed
	Metadata    map[string]interface{} `bson:"metadata" json:"metadata"`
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
	BookingInfo *BookingInfo       `bson:"booking_info,omitempty" json:"booking_info,omitempty"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}

// Location represents geographical coordinates and address
type Location struct {
	Address   string  `bson:"address" json:"address"`
	City      string  `bson:"city" json:"city"`
	Country   string  `bson:"country" json:"country"`
	Latitude  float64 `bson:"latitude" json:"latitude"`
	Longitude float64 `bson:"longitude" json:"longitude"`
	PlaceID   string  `bson:"place_id" json:"place_id"`
}

// BookingInfo represents booking reference information
type BookingInfo struct {
	BookingID          string    `bson:"booking_id" json:"booking_id"`
	Provider           string    `bson:"provider" json:"provider"` // booking.com, thefork
	ConfirmationNumber string    `bson:"confirmation_number" json:"confirmation_number"`
	Status             string    `bson:"status" json:"status"` // pending, confirmed, cancelled
	BookedAt           time.Time `bson:"booked_at" json:"booked_at"`
}

// CreateTripRequest represents a request to create a new trip
type CreateTripRequest struct {
	Title       string                 `json:"title" binding:"required"`
	Description string                 `json:"description"`
	Destination string                 `json:"destination" binding:"required"`
	StartDate   string                 `json:"start_date" binding:"required"`
	EndDate     string                 `json:"end_date" binding:"required"`
	Budget      float64                `json:"budget"`
	Currency    string                 `json:"currency"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// UpdateTripRequest represents a request to update a trip
type UpdateTripRequest struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Destination string                 `json:"destination"`
	StartDate   string                 `json:"start_date"`
	EndDate     string                 `json:"end_date"`
	Budget      float64                `json:"budget"`
	Currency    string                 `json:"currency"`
	Status      string                 `json:"status"`
	Metadata    map[string]interface{} `json:"metadata"`
}

// AddItineraryItemRequest represents a request to add an itinerary item
type AddItineraryItemRequest struct {
	Day         int      `json:"day" binding:"required"`
	Time        string   `json:"time" binding:"required"`
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description"`
	Location    Location `json:"location" binding:"required"`
	Category    string   `json:"category" binding:"required"`
	Cost        float64  `json:"cost"`
	Duration    int      `json:"duration"`
}

// Destination represents a travel destination
type Destination struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Country     string             `bson:"country" json:"country"`
	Description string             `bson:"description" json:"description"`
	Location    Location           `bson:"location" json:"location"`
	ImageURL    string             `bson:"image_url" json:"image_url"`
	Popular     bool               `bson:"popular" json:"popular"`
	Tags        []string           `bson:"tags" json:"tags"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}

// Place represents a place of interest within a destination
type Place struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`
	Description string             `bson:"description" json:"description"`
	Category    string             `bson:"category" json:"category"`
	Location    Location           `bson:"location" json:"location"`
	Rating      float64            `bson:"rating" json:"rating"`
	PriceLevel  int                `bson:"price_level" json:"price_level"` // 1-4 scale
	ImageURL    string             `bson:"image_url" json:"image_url"`
	Tags        []string           `bson:"tags" json:"tags"`
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
}

// SearchRequest represents a destination search request
type SearchRequest struct {
	Query   string   `json:"query" binding:"required"`
	Filters []string `json:"filters"`
}
