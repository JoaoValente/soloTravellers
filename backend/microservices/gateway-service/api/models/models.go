package models

import (
	"time"
)

// Generic request/response structures for the Gateway Service
// These are lightweight DTOs that don't contain business logic

// APIResponse represents a standard API response
type APIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	APIResponse
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// HealthCheckResponse represents a health check response
type HealthCheckResponse struct {
	Status    string            `json:"status"`
	Service   string            `json:"service"`
	Version   string            `json:"version"`
	Timestamp time.Time         `json:"timestamp"`
	Checks    map[string]string `json:"checks,omitempty"`
}

// MessageRequest represents a generic message request for RabbitMQ
type MessageRequest struct {
	Type    string                 `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// MessageResponse represents a generic message response from RabbitMQ
type MessageResponse struct {
	Type      string      `json:"type"`
	Data      interface{} `json:"data"`
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Error     string      `json:"error,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// AI Service Models

// TripPlanRequest represents a request to generate a trip plan
type TripPlanRequest struct {
	Destination    string                 `json:"destination" binding:"required"`
	Duration       int                    `json:"duration"`
	Budget         interface{}            `json:"budget"` // can be string preset or number
	BudgetAmount   float64                `json:"budget_amount"`
	BudgetCurrency string                 `json:"budget_currency"`
	Interests      []string               `json:"interests"`
	TravelStyle    string                 `json:"travel_style"`
	StartDate      string                 `json:"start_date"`
	EndDate        string                 `json:"end_date"`
	Routes         []RouteRequest         `json:"routes,omitempty"`
	Accommodations []AccommodationRequest `json:"accommodations,omitempty"`
	Restaurants    []RestaurantRequest    `json:"restaurants,omitempty"`
	Activities     []ActivityRequest      `json:"activities,omitempty"`
}

// RouteRequest represents a route in a trip plan request
type RouteRequest struct {
	From          string  `json:"from"`
	To            string  `json:"to"`
	TransportMode string  `json:"transport_mode"`
	DepartureTime string  `json:"departure_time"`
	ArrivalTime   string  `json:"arrival_time"`
	Cost          float64 `json:"cost"`
	Duration      int     `json:"duration"`
	BookingRef    string  `json:"booking_reference"`
	Notes         string  `json:"notes"`
}

// AccommodationRequest represents accommodation in a trip plan request
type AccommodationRequest struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	CheckIn    string   `json:"check_in"`
	CheckOut   string   `json:"check_out"`
	Location   string   `json:"location"`
	Cost       float64  `json:"cost"`
	Rating     float64  `json:"rating"`
	BookingRef string   `json:"booking_reference"`
	Amenities  []string `json:"amenities"`
	Notes      string   `json:"notes"`
}

// RestaurantRequest represents restaurant in a trip plan request
type RestaurantRequest struct {
	Name                string   `json:"name"`
	Cuisine             string   `json:"cuisine"`
	Location            string   `json:"location"`
	Date                string   `json:"date"`
	Time                string   `json:"time"`
	Cost                float64  `json:"cost"`
	Rating              float64  `json:"rating"`
	BookingRef          string   `json:"booking_reference"`
	DietaryRestrictions []string `json:"dietary_restrictions"`
	Notes               string   `json:"notes"`
}

// ActivityRequest represents activity in a trip plan request
type ActivityRequest struct {
	Name       string  `json:"name"`
	Category   string  `json:"category"`
	Location   string  `json:"location"`
	Date       string  `json:"date"`
	StartTime  string  `json:"start_time"`
	EndTime    string  `json:"end_time"`
	Cost       float64 `json:"cost"`
	Rating     float64 `json:"rating"`
	BookingRef string  `json:"booking_reference"`
	Duration   int     `json:"duration"`
	Notes      string  `json:"notes"`
}

// TripPlanResponse represents the response from AI trip generation
type TripPlanResponse struct {
	ID             string              `json:"id"`
	Destination    string              `json:"destination"`
	Duration       int                 `json:"duration"`
	TotalBudget    float64             `json:"total_budget"`
	Currency       string              `json:"currency"`
	Itinerary      []DayPlan           `json:"itinerary"`
	Recommendations []Recommendation   `json:"recommendations"`
	GeneratedAt    time.Time           `json:"generated_at"`
}

// DayPlan represents a single day in the trip plan
type DayPlan struct {
	Day           int              `json:"day"`
	Date          string           `json:"date"`
	Theme         string           `json:"theme"`
	Activities    []PlannedActivity `json:"activities"`
	EstimatedCost float64          `json:"estimated_cost"`
}

// PlannedActivity represents a planned activity in the itinerary
type PlannedActivity struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	StartTime   string   `json:"start_time"`
	EndTime     string   `json:"end_time"`
	Location    string   `json:"location"`
	Category    string   `json:"category"`
	Cost        float64  `json:"cost"`
	Rating      float64  `json:"rating,omitempty"`
	Tips        []string `json:"tips,omitempty"`
}

// Recommendation represents a recommendation from the AI
type Recommendation struct {
	Type        string  `json:"type"` // restaurant, attraction, activity, transport, accommodation
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Location    string  `json:"location"`
	Rating      float64 `json:"rating"`
	PriceLevel  int     `json:"price_level"`
	ImageURL    string  `json:"image_url"`
}
