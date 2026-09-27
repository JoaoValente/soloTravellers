package controllers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"solo-travellers-backend/microservices/user-service/api/models"
	"solo-travellers-backend/microservices/user-service/api/services"
	"solo-travellers-backend/shared/auth"
	"solo-travellers-backend/shared/validation"
)

type UserController struct {
	userService *services.UserService
	jwtSecret   string
}

func NewUserController(userService *services.UserService, jwtSecret string) *UserController {
	return &UserController{
		userService: userService,
		jwtSecret:   jwtSecret,
	}
}

// RegisterRoutes mounts the user endpoints under /api/v1/users. Everything
// except register and login relies on the gateway having set X-User-ID.
func (uc *UserController) RegisterRoutes(r *gin.Engine) {
	users := r.Group("/api/v1/users")
	users.POST("/register", uc.Register)
	users.POST("/login", uc.Login)
	users.GET("/profile", uc.GetProfile)
	users.PUT("/profile", uc.UpdateProfile)
	users.DELETE("/profile", uc.DeleteProfile)
	users.PUT("/password", uc.UpdatePassword)
	users.GET("/search", uc.SearchUsers)
}

func (uc *UserController) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	user, err := uc.userService.RegisterUser(req)
	if err != nil {
		c.JSON(registerStatus(err), gin.H{"error": err.Error()})
		return
	}

	token, err := auth.GenerateToken(uc.jwtSecret, user.ID.Hex(), auth.TokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User registered successfully",
		"user_id": user.ID.Hex(),
		"token":   token,
		"user":    user,
	})
}

func registerStatus(err error) int {
	if errors.Is(err, services.ErrEmailTaken) || errors.Is(err, services.ErrUsernameTaken) {
		return http.StatusConflict
	}
	return http.StatusInternalServerError
}

func (uc *UserController) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	user, err := uc.userService.AuthenticateUser(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	token, err := auth.GenerateToken(uc.jwtSecret, user.ID.Hex(), auth.TokenTTL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to issue token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"user_id": user.ID.Hex(),
		"token":   token,
		"user":    user,
	})
}

// GetProfile returns the authenticated user's own profile.
func (uc *UserController) GetProfile(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	user, err := uc.userService.GetUserByID(userID)
	if err != nil {
		c.JSON(userStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile retrieved successfully",
		"user":    user,
	})
}

func (uc *UserController) UpdateProfile(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	user, err := uc.userService.UpdateUserProfile(userID, req)
	if err != nil {
		c.JSON(userStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
		"user":    user,
	})
}

func (uc *UserController) DeleteProfile(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	if err := uc.userService.DeleteUser(userID); err != nil {
		c.JSON(userStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Profile deleted successfully"})
}

func (uc *UserController) SearchUsers(c *gin.Context) {
	if _, ok := requireUserID(c); !ok {
		return
	}

	query := c.Query("query")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter is required"})
		return
	}

	limit := 10
	if l, err := strconv.Atoi(c.DefaultQuery("limit", "10")); err == nil {
		limit = l
	}

	users, err := uc.userService.SearchUsers(query, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User search completed",
		"users":   users,
	})
}

func (uc *UserController) UpdatePassword(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}

	var req struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": validation.Message(err)})
		return
	}

	if err := uc.userService.UpdatePassword(userID, req.CurrentPassword, req.NewPassword); err != nil {
		c.JSON(userStatus(err), gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}

func userStatus(err error) int {
	if errors.Is(err, services.ErrUserNotFound) {
		return http.StatusNotFound
	}
	if errors.Is(err, services.ErrWrongPassword) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// requireUserID returns the user ID set by the gateway, or writes a 401.
func requireUserID(c *gin.Context) (string, bool) {
	userID := c.GetHeader(auth.UserIDHeader)
	if userID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User ID required"})
		return "", false
	}
	return userID, true
}
