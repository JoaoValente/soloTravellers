// Package geocode turns place names into coordinates using an OpenStreetMap
// Nominatim server. Results are cached in memory and upstream calls are spaced
// out to respect Nominatim's usage policy (at most one request per second).
package geocode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	maxQueryLength = 200
	maxResults     = 5
	maxCacheSize   = 2000
	userAgent      = "SoloTravellers/1.0 (+https://github.com/solo-travellers)"
)

// Result is one geocoding match.
type Result struct {
	DisplayName string  `json:"displayName"`
	Latitude    float64 `json:"latitude"`
	Longitude   float64 `json:"longitude"`
	Type        string  `json:"type"`
	Importance  float64 `json:"importance"`
}

type Geocoder struct {
	baseURL  string
	client   *http.Client
	interval time.Duration

	mu    sync.Mutex
	cache map[string][]Result

	throttle sync.Mutex
	lastCall time.Time
}

// New returns a Geocoder for the Nominatim server at baseURL.
func New(baseURL string) *Geocoder {
	return &Geocoder{
		baseURL:  strings.TrimRight(baseURL, "/"),
		client:   &http.Client{Timeout: 10 * time.Second},
		interval: time.Second,
		cache:    make(map[string][]Result),
	}
}

// Handler serves GET ?q=<place> as {"results": [...]}.
func (g *Geocoder) Handler(c *gin.Context) {
	query := strings.TrimSpace(c.Query("q"))
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "q is required"})
		return
	}
	if len(query) > maxQueryLength {
		c.JSON(http.StatusBadRequest, gin.H{"error": "q is too long"})
		return
	}

	results, err := g.Search(c.Request.Context(), query)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Geocoding is unavailable right now"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"results": results})
}

// Search returns up to maxResults matches for query, from the cache when possible.
func (g *Geocoder) Search(ctx context.Context, query string) ([]Result, error) {
	key := strings.ToLower(query)

	g.mu.Lock()
	cached, ok := g.cache[key]
	g.mu.Unlock()
	if ok {
		return cached, nil
	}

	results, err := g.fetch(ctx, query)
	if err != nil {
		return nil, err
	}

	g.mu.Lock()
	if len(g.cache) >= maxCacheSize {
		g.cache = make(map[string][]Result) // crude but bounded
	}
	g.cache[key] = results
	g.mu.Unlock()
	return results, nil
}

func (g *Geocoder) fetch(ctx context.Context, query string) ([]Result, error) {
	g.wait()

	params := url.Values{
		"q":      {query},
		"format": {"jsonv2"},
		"limit":  {strconv.Itoa(maxResults)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, g.baseURL+"/search?"+params.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoder returned %d", resp.StatusCode)
	}

	var raw []struct {
		DisplayName string  `json:"display_name"`
		Lat         string  `json:"lat"`
		Lon         string  `json:"lon"`
		Type        string  `json:"type"`
		Importance  float64 `json:"importance"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	results := make([]Result, 0, len(raw))
	for _, r := range raw {
		lat, errLat := strconv.ParseFloat(r.Lat, 64)
		lon, errLon := strconv.ParseFloat(r.Lon, 64)
		if errLat != nil || errLon != nil {
			continue
		}
		results = append(results, Result{
			DisplayName: r.DisplayName,
			Latitude:    lat,
			Longitude:   lon,
			Type:        r.Type,
			Importance:  r.Importance,
		})
	}
	return results, nil
}

// wait blocks until at least g.interval has passed since the previous upstream call.
func (g *Geocoder) wait() {
	g.throttle.Lock()
	defer g.throttle.Unlock()
	if d := g.interval - time.Since(g.lastCall); d > 0 {
		time.Sleep(d)
	}
	g.lastCall = time.Now()
}
