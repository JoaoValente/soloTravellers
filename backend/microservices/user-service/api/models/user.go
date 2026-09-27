package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents a user in the system
type User struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email          string             `bson:"email" json:"email"`
	Username       string             `bson:"username" json:"username"`
	Password       string             `bson:"password" json:"-"`
	FirstName      string             `bson:"first_name" json:"first_name"`
	LastName       string             `bson:"last_name" json:"last_name"`
	DateOfBirth    time.Time          `bson:"date_of_birth" json:"date_of_birth"`
	Country        string             `bson:"country" json:"country"`
	Location       string             `bson:"location" json:"location"`
	Bio            string             `bson:"bio" json:"bio"`
	ProfilePicture string             `bson:"profile_picture" json:"profile_picture"`
	JoinDate       string             `bson:"join_date" json:"join_date"`
	Interests      []string           `bson:"interests" json:"interests"`
	Avatar         string             `bson:"avatar" json:"avatar"`
	Stats          UserStats          `bson:"stats" json:"stats"`
	Preferences    UserPreferences    `bson:"preferences" json:"preferences"`
	CreatedAt      time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time          `bson:"updated_at" json:"updated_at"`
}

// UserProfile represents the public user profile
type UserProfile struct {
	ID        primitive.ObjectID `json:"id"`
	Username  string             `json:"username"`
	FirstName string             `json:"first_name"`
	LastName  string             `json:"last_name"`
	Country   string             `json:"country"`
	Interests []string           `json:"interests"`
	Avatar    string             `json:"avatar"`
	CreatedAt time.Time          `json:"created_at"`
}

// LoginRequest represents a login request
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// RegisterRequest represents a registration request
type RegisterRequest struct {
	Email     string   `json:"email" binding:"required,email"`
	Username  string   `json:"username"` // optional, derived from the email when empty
	Password  string   `json:"password" binding:"required,min=8,max=72"`
	FirstName string   `json:"first_name" binding:"required,max=60"`
	LastName  string   `json:"last_name" binding:"required,max=60"`
	Country   string   `json:"country"`
	Interests []string `json:"interests"`
}

// UpdateProfileRequest represents a profile update request
// Bio, Location and Avatar are pointers so they can be cleared with "".
type UpdateProfileRequest struct {
	FirstName string   `json:"first_name" binding:"max=60"`
	LastName  string   `json:"last_name" binding:"max=60"`
	Country   string   `json:"country" binding:"max=80"`
	Interests []string `json:"interests" binding:"max=30"`
	Avatar    *string  `json:"avatar" binding:"omitempty,max=500"`
	Bio       *string  `json:"bio" binding:"omitempty,max=1000"`
	Location  *string  `json:"location" binding:"omitempty,max=120"`

	Preferences *UserPreferences `json:"preferences"`
}

// UserStats represents user statistics
type UserStats struct {
	TripsCount       int     `bson:"trips_count" json:"trips_count"`
	CountriesVisited int     `bson:"countries_visited" json:"countries_visited"`
	MilesTraversed   int     `bson:"miles_traversed" json:"miles_traversed"`
	ConnectionsCount int     `bson:"connections_count" json:"connections_count"`
	MatchesCount     int     `bson:"matches_count" json:"matches_count"`
	Rating           float64 `bson:"rating" json:"rating"`
}

// UserPreferences represents user travel preferences
type UserPreferences struct {
	TravelStyle []string `bson:"travel_style" json:"travel_style"`
	BudgetRange string   `bson:"budget_range" json:"budget_range"`
	Interests   []string `bson:"interests" json:"interests"`
}
