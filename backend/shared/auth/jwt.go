// Package auth issues and validates the JWTs used between the frontend, the
// gateway and the user service.
package auth

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// UserIDHeader carries the authenticated user's ID from the gateway to the
// internal services. The gateway always overwrites it, never trusts the client.
const UserIDHeader = "X-User-ID"

// TokenTTL is how long an issued token stays valid.
const TokenTTL = 24 * time.Hour

const minSecretLength = 16

var ErrInvalidToken = errors.New("invalid or expired token")

// GenerateToken returns a signed HS256 token whose subject is userID.
func GenerateToken(secret, userID string, ttl time.Duration) (string, error) {
	if err := checkSecret(secret); err != nil {
		return "", err
	}
	if userID == "" {
		return "", errors.New("user ID is required")
	}

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

// ParseToken validates the token and returns the user ID it was issued for.
func ParseToken(secret, tokenString string) (string, error) {
	if err := checkSecret(secret); err != nil {
		return "", err
	}

	claims := &jwt.RegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid || claims.Subject == "" {
		return "", ErrInvalidToken
	}
	return claims.Subject, nil
}

// RequireAuth rejects requests without a valid "Authorization: Bearer <jwt>"
// header. On success it replaces any client-supplied X-User-ID header with the
// user ID from the token.
func RequireAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		tokenString, found := strings.CutPrefix(header, "Bearer ")
		if !found || tokenString == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "authentication required"})
			return
		}

		userID, err := ParseToken(secret, tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
			return
		}

		c.Request.Header.Set(UserIDHeader, userID)
		c.Next()
	}
}

// StripUserID removes any client-supplied X-User-ID header. Use it on public
// routes that are proxied to internal services.
func StripUserID() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request.Header.Del(UserIDHeader)
		c.Next()
	}
}

func checkSecret(secret string) error {
	if len(secret) < minSecretLength {
		return fmt.Errorf("JWT secret must be at least %d characters", minSecretLength)
	}
	return nil
}
