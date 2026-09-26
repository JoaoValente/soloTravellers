package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-secret-with-enough-length"

func TestTokenRoundTrip(t *testing.T) {
	token, err := GenerateToken(testSecret, "user-1", time.Hour)
	if err != nil {
		t.Fatalf("GenerateToken: %v", err)
	}
	got, err := ParseToken(testSecret, token)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}
	if got != "user-1" {
		t.Errorf("user ID = %q, want user-1", got)
	}
}

func TestParseTokenRejectsBadTokens(t *testing.T) {
	expired, _ := GenerateToken(testSecret, "user-1", -time.Minute)
	otherSecret, _ := GenerateToken("a-different-secret-value", "user-1", time.Hour)

	noExpiry, _ := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{Subject: "user-1"}).
		SignedString([]byte(testSecret))
	// "alg: none" tokens must never be accepted.
	unsigned, _ := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.RegisteredClaims{
		Subject:   "user-1",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}).SignedString(jwt.UnsafeAllowNoneSignatureType)

	tests := map[string]string{
		"empty":        "",
		"garbage":      "not-a-jwt",
		"expired":      expired,
		"wrong secret": otherSecret,
		"no expiry":    noExpiry,
		"alg none":     unsigned,
	}
	for name, token := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseToken(testSecret, token); err == nil {
				t.Errorf("expected error for %s token", name)
			}
		})
	}
}

func TestShortSecretRejected(t *testing.T) {
	if _, err := GenerateToken("short", "user-1", time.Hour); err == nil {
		t.Error("GenerateToken accepted a short secret")
	}
	if _, err := ParseToken("short", "x"); err == nil {
		t.Error("ParseToken accepted a short secret")
	}
}

func TestRequireAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)
	valid, _ := GenerateToken(testSecret, "real-user", time.Hour)

	newRouter := func() *gin.Engine {
		r := gin.New()
		r.GET("/private", RequireAuth(testSecret), func(c *gin.Context) {
			c.String(http.StatusOK, c.GetHeader(UserIDHeader))
		})
		return r
	}

	tests := []struct {
		name       string
		authHeader string
		userHeader string
		wantStatus int
		wantBody   string
	}{
		{"no header", "", "", http.StatusUnauthorized, ""},
		{"not bearer", "Basic abc", "", http.StatusUnauthorized, ""},
		{"bad token", "Bearer nope", "", http.StatusUnauthorized, ""},
		{"valid token", "Bearer " + valid, "", http.StatusOK, "real-user"},
		{"client X-User-ID is overwritten", "Bearer " + valid, "attacker", http.StatusOK, "real-user"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/private", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			if tt.userHeader != "" {
				req.Header.Set(UserIDHeader, tt.userHeader)
			}
			w := httptest.NewRecorder()
			newRouter().ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && w.Body.String() != tt.wantBody {
				t.Errorf("body = %q, want %q", w.Body.String(), tt.wantBody)
			}
		})
	}
}
