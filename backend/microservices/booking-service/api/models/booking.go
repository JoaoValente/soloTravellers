package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Booking represents a hotel or restaurant booking
type Booking struct {
	ID                 primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID             primitive.ObjectID `bson:"user_id" json:"user_id"`
	TripID             primitive.ObjectID `bson:"trip_id,omitempty" json:"trip_id,omitempty"`
	Type               string             `bson:"type" json:"type"` // hotel, restaurant
	ProviderID         string             `bson:"provider_id" json:"provider_id"`
	Provider           string             `bson:"provider" json:"provider"` // booking.com, thefork
	Name               string             `bson:"name" json:"name"`
	Location           Location           `bson:"location" json:"location"`
	CheckIn            time.Time          `bson:"check_in,omitempty" json:"check_in,omitempty"`
	CheckOut           time.Time          `bson:"check_out,omitempty" json:"check_out,omitempty"`
	ReservationTime    time.Time          `bson:"reservation_time,omitempty" json:"reservation_time,omitempty"`
	Guests             int                `bson:"guests" json:"guests"`
	Rooms              int                `bson:"rooms,omitempty" json:"rooms,omitempty"` // for hotels
	SpecialRequests    string             `bson:"special_requests,omitempty" json:"special_requests,omitempty"`
	TotalCost          float64            `bson:"total_cost" json:"total_cost"`
	Currency           string             `bson:"currency" json:"currency"`
	Status             string             `bson:"status" json:"status"` // pending, confirmed, cancelled
	ConfirmationNumber string             `bson:"confirmation_number" json:"confirmation_number"`
	CreatedAt          time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt          time.Time          `bson:"updated_at" json:"updated_at"`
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

// HotelBookingRequest records a hotel stay the traveller has reserved.
// There is no booking provider yet, so the reservation details (name,
// confirmation number) come from the traveller.
type HotelBookingRequest struct {
	HotelID            string  `json:"hotel_id"`
	Name               string  `json:"name" binding:"required,max=200"`
	Address            string  `json:"address" binding:"max=300"`
	City               string  `json:"city" binding:"max=120"`
	CheckIn            string  `json:"check_in" binding:"required"`
	CheckOut           string  `json:"check_out" binding:"required"`
	Rooms              int     `json:"rooms" binding:"omitempty,min=1,max=50"`
	Guests             int     `json:"guests" binding:"omitempty,min=1,max=100"`
	TotalPrice         float64 `json:"total_price" binding:"min=0"`
	Currency           string  `json:"currency" binding:"max=3"`
	TripID             string  `json:"trip_id"`
	ConfirmationNumber string  `json:"confirmation_number" binding:"max=100"`
	SpecialRequests    string  `json:"special_requests" binding:"max=1000"`
}

// RestaurantBookingRequest records a restaurant table the traveller has reserved.
type RestaurantBookingRequest struct {
	RestaurantID       string  `json:"restaurant_id"`
	Name               string  `json:"name" binding:"required,max=200"`
	Address            string  `json:"address" binding:"max=300"`
	City               string  `json:"city" binding:"max=120"`
	Date               string  `json:"date" binding:"required"`
	Time               string  `json:"time" binding:"required"`
	Guests             int     `json:"guests" binding:"omitempty,min=1,max=100"`
	TotalPrice         float64 `json:"total_price" binding:"min=0"`
	Currency           string  `json:"currency" binding:"max=3"`
	TripID             string  `json:"trip_id"`
	ConfirmationNumber string  `json:"confirmation_number" binding:"max=100"`
	SpecialRequests    string  `json:"special_requests" binding:"max=1000"`
}

// Hotel represents hotel information from booking providers
type Hotel struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	Location      Location  `json:"location"`
	Rating        float64   `json:"rating"`
	PricePerNight float64   `json:"price_per_night"`
	Currency      string    `json:"currency"`
	Amenities     []string  `json:"amenities"`
	Images        []string  `json:"images"`
	Provider      string    `json:"provider"`
	ProviderID    string    `json:"provider_id"`
	Availability  bool      `json:"availability"`
	CheckIn       time.Time `json:"check_in,omitempty"`
	CheckOut      time.Time `json:"check_out,omitempty"`
}

// Restaurant represents restaurant information from booking providers
type Restaurant struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Location     Location `json:"location"`
	Cuisine      string   `json:"cuisine"`
	Rating       float64  `json:"rating"`
	PriceLevel   int      `json:"price_level"` // 1-4 scale
	Images       []string `json:"images"`
	Provider     string   `json:"provider"`
	ProviderID   string   `json:"provider_id"`
	Availability bool     `json:"availability"`
	OpeningHours string   `json:"opening_hours"`
}

// BookingResponse represents a booking confirmation response
type BookingResponse struct {
	BookingID          string    `json:"booking_id"`
	ConfirmationNumber string    `json:"confirmation_number"`
	Status             string    `json:"status"`
	Message            string    `json:"message"`
	BookedAt           time.Time `json:"booked_at"`
	TotalCost          float64   `json:"total_cost"`
	Currency           string    `json:"currency"`
}
