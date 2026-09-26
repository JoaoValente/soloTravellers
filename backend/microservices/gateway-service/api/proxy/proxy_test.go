package proxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// gin's writer needs a real http.CloseNotifier for ReverseProxy, which
// httptest.ResponseRecorder is not, so these tests go through a real server.
func newGateway(t *testing.T, h gin.HandlerFunc, path string) *httptest.Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Any(path, h)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

func TestProxyForwardsAndSanitises(t *testing.T) {
	var got *http.Request
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("X-Custom", "kept")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("hello"))
	}))
	defer upstream.Close()

	h, err := New(upstream.URL, "/api/v1/ai")
	if err != nil {
		t.Fatal(err)
	}
	gateway := newGateway(t, h, "/api/v1/ai/*path")

	req, _ := http.NewRequest(http.MethodPost, gateway.URL+"/api/v1/ai/chat?x=1", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("X-User-ID", "abc")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated || string(body) != "hello" {
		t.Fatalf("response = %d %q", resp.StatusCode, body)
	}
	if got.URL.Path != "/chat" || got.URL.RawQuery != "x=1" || got.Method != http.MethodPost {
		t.Errorf("upstream saw %s %s", got.Method, got.URL.String())
	}
	if got.Header.Get("Authorization") != "" {
		t.Error("Authorization header leaked to upstream")
	}
	if got.Header.Get("X-User-ID") != "abc" {
		t.Error("X-User-ID set by auth middleware was not forwarded")
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Error("upstream CORS header was not stripped")
	}
	if resp.Header.Get("X-Custom") != "kept" {
		t.Error("other upstream headers should be preserved")
	}
}

func TestProxyReturns502WhenUpstreamDown(t *testing.T) {
	upstream := httptest.NewServer(http.NotFoundHandler())
	url := upstream.URL
	upstream.Close() // nothing is listening any more

	h, err := New(url, "")
	if err != nil {
		t.Fatal(err)
	}
	gateway := newGateway(t, h, "/x")

	resp, err := http.Get(gateway.URL + "/x")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", resp.StatusCode)
	}
	if resp.Header.Get("Content-Type") != "application/json" {
		t.Error("502 should be JSON")
	}
}
