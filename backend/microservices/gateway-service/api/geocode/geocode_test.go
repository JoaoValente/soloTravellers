package geocode

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/gin-gonic/gin"
)

func fakeNominatim(t *testing.T, calls *int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(calls, 1)
		if r.URL.Path != "/search" || r.URL.Query().Get("q") == "" || r.Header.Get("User-Agent") == "" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		_, _ = io.WriteString(w, `[{"display_name":"Lisbon, Portugal","lat":"38.7077","lon":"-9.1365","type":"city","importance":0.8},
			{"display_name":"broken","lat":"x","lon":"y"}]`)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newRouter(g *Geocoder) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/geocode", g.Handler)
	return r
}

func TestGeocodeParsesAndCaches(t *testing.T) {
	var calls int32
	g := New(fakeNominatim(t, &calls).URL)
	g.interval = 0
	r := newRouter(g)

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/geocode?q=Lisbon", nil))
		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, body %s", w.Code, w.Body)
		}
		var body struct{ Results []Result }
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if len(body.Results) != 1 || body.Results[0].Latitude != 38.7077 || body.Results[0].Longitude != -9.1365 {
			t.Fatalf("unexpected results: %+v", body.Results)
		}
	}
	if calls != 1 {
		t.Fatalf("upstream called %d times, want 1 (second lookup should be cached)", calls)
	}
}

func TestGeocodeRejectsBadQueries(t *testing.T) {
	var calls int32
	r := newRouter(New(fakeNominatim(t, &calls).URL))

	for _, path := range []string{"/geocode", "/geocode?q=", "/geocode?q=" + longQuery()} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400", path, w.Code)
		}
	}
	if calls != 0 {
		t.Fatalf("upstream called %d times for invalid queries", calls)
	}
}

func TestGeocodeUpstreamFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	g := New(srv.URL)
	g.interval = 0

	w := httptest.NewRecorder()
	newRouter(g).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/geocode?q=Paris", nil))
	if w.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", w.Code)
	}
}

func longQuery() string {
	b := make([]byte, maxQueryLength+1)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}
