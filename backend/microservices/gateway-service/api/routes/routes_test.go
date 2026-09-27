package routes

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"solo-travellers-backend/microservices/gateway-service/api/config"
	"solo-travellers-backend/shared/auth"
)

const testSecret = "gateway-test-secret-value"

// echoService replies with the method, path and the X-User-ID it received.
func echoService(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, r.Method+" "+r.URL.Path+" user="+r.Header.Get(auth.UserIDHeader))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newGateway(t *testing.T) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	svc := echoService(t)

	r := gin.New()
	err := SetupRoutes(r, config.Config{
		JWTSecret:         testSecret,
		UserServiceURL:    svc.URL,
		TripServiceURL:    svc.URL,
		BookingServiceURL: svc.URL,
		AIServiceURL:      svc.URL,
	})
	if err != nil {
		t.Fatal(err)
	}
	gw := httptest.NewServer(r)
	t.Cleanup(gw.Close)
	return gw
}

func TestGatewayRouting(t *testing.T) {
	gw := newGateway(t)
	token, _ := auth.GenerateToken(testSecret, "user-42", time.Hour)

	tests := []struct {
		name       string
		method     string
		path       string
		token      string
		clientID   string
		wantStatus int
		wantBody   string
	}{
		{"register is public", "POST", "/api/v1/users/register", "", "", 200, "POST /api/v1/users/register user="},
		{"login is public", "POST", "/api/v1/users/login", "", "", 200, "POST /api/v1/users/login user="},
		{"public route drops a spoofed X-User-ID", "POST", "/api/v1/users/login", "", "attacker", 200, "POST /api/v1/users/login user="},
		{"profile needs a token", "GET", "/api/v1/users/profile", "", "", 401, ""},
		{"profile with token", "GET", "/api/v1/users/profile", token, "", 200, "GET /api/v1/users/profile user=user-42"},
		{"token overrides a spoofed X-User-ID", "GET", "/api/v1/users/profile", token, "attacker", 200, "GET /api/v1/users/profile user=user-42"},
		{"trips without slash", "GET", "/api/v1/trips", token, "", 200, "GET /api/v1/trips user=user-42"},
		{"trips need a token", "GET", "/api/v1/trips", "", "", 401, ""},
		{"trip by id", "PUT", "/api/v1/trips/abc", token, "", 200, "PUT /api/v1/trips/abc user=user-42"},
		{"nested itinerary path", "DELETE", "/api/v1/trips/abc/itinerary/xyz", token, "", 200, "DELETE /api/v1/trips/abc/itinerary/xyz user=user-42"},
		{"bookings without slash", "GET", "/api/v1/bookings", token, "", 200, "GET /api/v1/bookings user=user-42"},
		{"bookings need a token", "POST", "/api/v1/bookings/hotels", "", "", 401, ""},
		{"discover is public", "GET", "/api/v1/discover/destinations", "", "", 200, "GET /api/v1/discover/destinations user="},
		{"ai needs a token", "POST", "/api/v1/ai/chat", "", "", 401, ""},
		{"ai path prefix is stripped", "POST", "/api/v1/ai/chat", token, "", 200, "POST /chat user=user-42"},
		{"geocoding needs a token", "GET", "/api/v1/map/geocode?q=Paris", "", "", 401, ""},
		{"map config is public", "GET", "/api/v1/map/config", "", "", 200, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest(tt.method, gw.URL+tt.path, nil)
			if tt.token != "" {
				req.Header.Set("Authorization", "Bearer "+tt.token)
			}
			if tt.clientID != "" {
				req.Header.Set(auth.UserIDHeader, tt.clientID)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			defer resp.Body.Close()
			body, _ := io.ReadAll(resp.Body)

			if resp.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %q)", resp.StatusCode, tt.wantStatus, body)
			}
			if tt.wantBody != "" && string(body) != tt.wantBody {
				t.Errorf("upstream saw %q, want %q", body, tt.wantBody)
			}
		})
	}
}

func TestRejectsBadServiceURL(t *testing.T) {
	gin.SetMode(gin.TestMode)
	err := SetupRoutes(gin.New(), config.Config{JWTSecret: testSecret, UserServiceURL: "://bad"})
	if err == nil {
		t.Error("expected an error for an invalid service URL")
	}
}
