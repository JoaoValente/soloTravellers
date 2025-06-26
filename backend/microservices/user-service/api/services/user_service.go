package services

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"golang.org/x/crypto/bcrypt"

	"solo-travellers-backend/microservices/user-service/api/models"
	"solo-travellers-backend/shared/mongodb"
)

type UserService struct {
	db         *mongodb.MongoDBClient
	collection *mongo.Collection
}

func NewUserService(db *mongodb.MongoDBClient) *UserService {
	return &UserService{
		db:         db,
		collection: db.Database.Collection("users"),
	}
}

// RegisterUser creates a new user account
func (s *UserService) RegisterUser(req models.RegisterRequest) (*models.User, error) {
	// Check if user already exists
	existingUser, err := s.GetUserByEmail(req.Email)
	if err == nil && existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	// Check if username is taken
	existingUser, err = s.GetUserByUsername(req.Username)
	if err == nil && existingUser != nil {
		return nil, errors.New("username is already taken")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user
	user := &models.User{
		ID:        primitive.NewObjectID(),
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Country:   req.Country,
		Interests: req.Interests,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Insert into database
	_, err = s.collection.InsertOne(context.TODO(), user)
	if err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// AuthenticateUser validates user credentials and returns user if valid
func (s *UserService) AuthenticateUser(req models.LoginRequest) (*models.User, error) {
	user, err := s.GetUserByEmail(req.Email)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	// Check password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

// GetUserByID retrieves a user by their ID
func (s *UserService) GetUserByID(userID string) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	var user models.User
	err = s.collection.FindOne(context.TODO(), bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to retrieve user")
	}

	return &user, nil
}

// GetUserByEmail retrieves a user by their email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	var user models.User
	err := s.collection.FindOne(context.TODO(), bson.M{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to retrieve user")
	}

	return &user, nil
}

// GetUserByUsername retrieves a user by their username
func (s *UserService) GetUserByUsername(username string) (*models.User, error) {
	var user models.User
	err := s.collection.FindOne(context.TODO(), bson.M{"username": username}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, errors.New("user not found")
		}
		return nil, errors.New("failed to retrieve user")
	}

	return &user, nil
}

// UpdateUserProfile updates user profile information
func (s *UserService) UpdateUserProfile(userID string, req models.UpdateProfileRequest) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, errors.New("invalid user ID")
	}

	// Build update document
	updateDoc := bson.M{
		"updated_at": time.Now(),
	}

	if req.FirstName != "" {
		updateDoc["first_name"] = req.FirstName
	}
	if req.LastName != "" {
		updateDoc["last_name"] = req.LastName
	}
	if req.Country != "" {
		updateDoc["country"] = req.Country
	}
	if req.Interests != nil {
		updateDoc["interests"] = req.Interests
	}
	if req.Avatar != "" {
		updateDoc["avatar"] = req.Avatar
	}

	// Update user
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$set": updateDoc},
	)
	if err != nil {
		return nil, errors.New("failed to update user profile")
	}

	// Return updated user
	return s.GetUserByID(userID)
}

// DeleteUser deletes a user account
func (s *UserService) DeleteUser(userID string) error {
	objectID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return errors.New("invalid user ID")
	}

	result, err := s.collection.DeleteOne(context.TODO(), bson.M{"_id": objectID})
	if err != nil {
		return errors.New("failed to delete user")
	}

	if result.DeletedCount == 0 {
		return errors.New("user not found")
	}

	return nil
}

// GetUserProfile returns public user profile
func (s *UserService) GetUserProfile(userID string) (*models.UserProfile, error) {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	profile := &models.UserProfile{
		ID:        user.ID,
		Username:  user.Username,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		Country:   user.Country,
		Interests: user.Interests,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
	}

	return profile, nil
}

// UpdatePassword updates user password
func (s *UserService) UpdatePassword(userID string, currentPassword, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Verify current password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(currentPassword))
	if err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash new password")
	}

	// Update password
	objectID, _ := primitive.ObjectIDFromHex(userID)
	_, err = s.collection.UpdateOne(
		context.TODO(),
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{
			"password":   string(hashedPassword),
			"updated_at": time.Now(),
		}},
	)
	if err != nil {
		return errors.New("failed to update password")
	}

	return nil
}

// SearchUsers searches for users by username or name
func (s *UserService) SearchUsers(query string, limit int) ([]models.UserProfile, error) {
	// Create search filter
	filter := bson.M{
		"$or": []bson.M{
			{"username": bson.M{"$regex": query, "$options": "i"}},
			{"first_name": bson.M{"$regex": query, "$options": "i"}},
			{"last_name": bson.M{"$regex": query, "$options": "i"}},
		},
	}

	cursor, err := s.collection.Find(context.TODO(), filter)
	if err != nil {
		return nil, errors.New("failed to search users")
	}
	defer cursor.Close(context.TODO())

	var users []models.User
	err = cursor.All(context.TODO(), &users)
	if err != nil {
		return nil, errors.New("failed to decode search results")
	}

	// Convert to public profiles
	profiles := make([]models.UserProfile, len(users))
	for i, user := range users {
		profiles[i] = models.UserProfile{
			ID:        user.ID,
			Username:  user.Username,
			FirstName: user.FirstName,
			LastName:  user.LastName,
			Country:   user.Country,
			Interests: user.Interests,
			Avatar:    user.Avatar,
			CreatedAt: user.CreatedAt,
		}
	}

	return profiles, nil
}
