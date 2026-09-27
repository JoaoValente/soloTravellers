package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"
	"regexp"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"

	"solo-travellers-backend/microservices/user-service/api/models"
	"solo-travellers-backend/shared/mail"
	"solo-travellers-backend/shared/mongodb"
)

var (
	ErrEmailTaken         = errors.New("user with this email already exists")
	ErrUsernameTaken      = errors.New("username is already taken")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrUserNotFound       = errors.New("user not found")
	ErrWrongPassword      = errors.New("current password is incorrect")
)

type UserService struct {
	db         *mongodb.MongoDBClient
	collection *mongo.Collection
	mailer     *mail.Mailer
}

func NewUserService(db *mongodb.MongoDBClient, mailer *mail.Mailer) *UserService {
	return &UserService{
		db:         db,
		collection: db.GetCollection("users"),
		mailer:     mailer,
	}
}

// EnsureIndexes creates the unique indexes that make registration race-free.
func (s *UserService) EnsureIndexes(ctx context.Context) error {
	_, err := s.collection.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{Keys: bson.D{{Key: "email", Value: 1}}, Options: options.Index().SetUnique(true)},
		{Keys: bson.D{{Key: "username", Value: 1}}, Options: options.Index().SetUnique(true)},
	})
	return err
}

// normalizeEmail makes email lookups case-insensitive.
func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

// defaultUsername derives a username from the email's local part.
func (s *UserService) defaultUsername(email string) string {
	base, _, _ := strings.Cut(email, "@")
	if _, err := s.GetUserByUsername(base); errors.Is(err, ErrUserNotFound) {
		return base
	}
	suffix := make([]byte, 2)
	_, _ = rand.Read(suffix)
	return base + hex.EncodeToString(suffix)
}

// RegisterUser creates a new user account
func (s *UserService) RegisterUser(req models.RegisterRequest) (*models.User, error) {
	email := normalizeEmail(req.Email)

	if _, err := s.GetUserByEmail(email); err == nil {
		return nil, ErrEmailTaken
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = s.defaultUsername(email)
	} else if _, err := s.GetUserByUsername(username); err == nil {
		return nil, ErrUsernameTaken
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	now := time.Now()
	user := &models.User{
		ID:        primitive.NewObjectID(),
		Email:     email,
		Username:  username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Country:   req.Country,
		Interests: req.Interests,
		JoinDate:  now.Format("January 2006"),
		CreatedAt: now,
		UpdatedAt: now,
	}

	// The unique indexes are the source of truth if two registrations race.
	if _, err = s.collection.InsertOne(context.TODO(), user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			if strings.Contains(err.Error(), "username") {
				return nil, ErrUsernameTaken
			}
			return nil, ErrEmailTaken
		}
		return nil, errors.New("failed to create user")
	}

	// Don't let a slow/failing mail relay delay or fail registration.
	go func() {
		if err := s.mailer.SendWelcomeEmail(user.Email, user.FirstName); err != nil {
			log.Printf("mail: failed to send welcome email to %s: %v", user.Email, err)
		}
	}()

	return user, nil
}

// AuthenticateUser validates user credentials and returns user if valid
func (s *UserService) AuthenticateUser(req models.LoginRequest) (*models.User, error) {
	user, err := s.GetUserByEmail(normalizeEmail(req.Email))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredentials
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
			return nil, ErrUserNotFound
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
			return nil, ErrUserNotFound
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
			return nil, ErrUserNotFound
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
	if req.Avatar != nil {
		updateDoc["avatar"] = *req.Avatar
	}
	if req.Bio != nil {
		updateDoc["bio"] = *req.Bio
	}
	if req.Location != nil {
		updateDoc["location"] = *req.Location
	}
	if req.Preferences != nil {
		updateDoc["preferences"] = *req.Preferences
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
		return ErrUserNotFound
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
		return ErrWrongPassword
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
			{"username": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
			{"first_name": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
			{"last_name": bson.M{"$regex": regexp.QuoteMeta(query), "$options": "i"}},
		},
	}

	opts := options.Find()
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := s.collection.Find(context.TODO(), filter, opts)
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
