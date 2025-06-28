# Backend Migration Guide

This guide explains how to update your Go backend services to use the self-hosted APIs instead of commercial ones.

## 📁 File Structure Changes

No changes to the overall project structure are needed. Only service implementations need to be updated.

## 🔄 Service Updates Required

### 1. Booking Service (`booking-service`)

**Replace these integrations:**
- Booking.com API → OpenTripMap API
- TheFork API → OpenTripMap + Overpass API

**Sample Go code changes:**

```go
// OLD: Booking.com integration
type BookingClient struct {
    APIKey string
    BaseURL string
}

// NEW: OpenTripMap integration
type OpenTripMapClient struct {
    BaseURL string // http://opentripmap:5000
}

// Example: Search accommodations
func (c *OpenTripMapClient) SearchAccommodations(location string, checkIn, checkOut time.Time) ([]Accommodation, error) {
    url := fmt.Sprintf("%s/0.1/places/geoname?name=%s&kinds=accomodations", c.BaseURL, location)
    
    resp, err := http.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var places []Place
    if err := json.NewDecoder(resp.Body).Decode(&places); err != nil {
        return nil, err
    }
    
    // Convert to your Accommodation struct
    accommodations := make([]Accommodation, len(places))
    for i, place := range places {
        accommodations[i] = Accommodation{
            ID:       place.XID,
            Name:     place.Name,
            Address:  place.Address,
            Rating:   place.Rate,
            // ... map other fields
        }
    }
    
    return accommodations, nil
}

// Example: Search restaurants using Overpass API
func (c *OverpassClient) SearchRestaurants(lat, lon float64, radius int) ([]Restaurant, error) {
    query := fmt.Sprintf(`
        [out:json][timeout:25];
        (
            node["amenity"="restaurant"](around:%d,%f,%f);
            way["amenity"="restaurant"](around:%d,%f,%f);
            relation["amenity"="restaurant"](around:%d,%f,%f);
        );
        out center;
    `, radius, lat, lon, radius, lat, lon, radius, lat, lon)
    
    resp, err := http.Post(c.BaseURL, "text/plain", strings.NewReader(query))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result OverpassResult
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    // Convert to Restaurant structs
    restaurants := make([]Restaurant, len(result.Elements))
    for i, element := range result.Elements {
        restaurants[i] = Restaurant{
            ID:      fmt.Sprintf("%d", element.ID),
            Name:    element.Tags["name"],
            Cuisine: element.Tags["cuisine"],
            Phone:   element.Tags["phone"],
            Website: element.Tags["website"],
            Lat:     element.Lat,
            Lon:     element.Lon,
        }
    }
    
    return restaurants, nil
}
```

### 2. AI Service (`ai-service`)

**Replace these integrations:**
- OpenAI API → Ollama API
- ViaMichelin API → OpenRouteService API

**Sample Go code changes:**

```go
// OLD: OpenAI integration
type OpenAIClient struct {
    APIKey string
    BaseURL string
}

// NEW: Ollama integration
type OllamaClient struct {
    BaseURL string // http://ollama:11434
}

// Example: Generate text with Ollama
func (c *OllamaClient) GenerateText(prompt string) (string, error) {
    reqBody := map[string]interface{}{
        "model":  "llama3.1:8b",
        "prompt": prompt,
        "stream": false,
    }
    
    jsonBody, err := json.Marshal(reqBody)
    if err != nil {
        return "", err
    }
    
    resp, err := http.Post(c.BaseURL+"/api/generate", "application/json", bytes.NewBuffer(jsonBody))
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return "", err
    }
    
    return result["response"].(string), nil
}

// OLD: ViaMichelin routing
type ViaMichelinClient struct {
    APIKey string
}

// NEW: OpenRouteService routing
type OpenRouteServiceClient struct {
    BaseURL string // http://openrouteservice:8080
}

func (c *OpenRouteServiceClient) GetDirections(start, end []float64) (*Route, error) {
    reqBody := map[string]interface{}{
        "coordinates": [][]float64{start, end},
    }
    
    jsonBody, err := json.Marshal(reqBody)
    if err != nil {
        return nil, err
    }
    
    resp, err := http.Post(
        c.BaseURL+"/ors/v2/directions/driving-car",
        "application/json",
        bytes.NewBuffer(jsonBody),
    )
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result RouteResult
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    return &result.Routes[0], nil
}
```

### 3. Python AI Service Migration (ai-service)

**Note**: The AI service is implemented in **Python with Flask**, not Go. It integrates with Ollama for LLM capabilities.

**Migration Summary:**
- OpenAI API → Ollama Local LLM
- External API calls → Local HTTP requests
- API key authentication → No authentication needed
- Rate limits → No limits
- Usage costs → Free

**Python implementation highlights:**

```python
# NEW: Ollama client (ollama_client.py)
import requests
import json

class OllamaClient:
    def __init__(self, ollama_url="http://localhost:11434"):
        self.ollama_url = ollama_url
        self.api_url = f"{ollama_url}/api"
        self.default_model = "llama3.1:8b"
        self.enabled = self._check_connection()
    
    def _check_connection(self):
        """Check if Ollama is available"""
        try:
            response = requests.get(f"{self.api_url}/tags", timeout=5)
            return response.status_code == 200
        except:
            return False
    
    def generate_travel_response(self, message, context=None):
        """Generate travel advice using local Ollama"""
        if not self.enabled:
            return self._generate_fallback_response(message)
        
        system_prompt = """You are an expert travel assistant specializing in solo travel.
        Provide personalized, practical advice for solo travelers including destinations,
        accommodations, restaurants, activities, safety tips, and budget planning.
        Keep responses concise but helpful."""
        
        full_prompt = f"{system_prompt}\n\nUser: {message}\nAssistant:"
        
        payload = {
            "model": self.default_model,
            "prompt": full_prompt,
            "stream": False,
            "options": {
                "temperature": 0.7,
                "num_predict": 400
            }
        }
        
        try:
            response = requests.post(
                f"{self.api_url}/generate",
                json=payload,
                timeout=60
            )
            
            if response.status_code == 200:
                result = response.json()
                return result.get('response', '').strip()
        except Exception as e:
            logger.error(f"Ollama generation error: {e}")
        
        return self._generate_fallback_response(message)
    
    def generate_itinerary(self, destination, duration, budget, interests):
        """Generate detailed travel itinerary"""
        prompt = f"""Create a detailed {duration}-day itinerary for a solo traveler 
        visiting {destination} with a budget of ${budget}. 
        Interests: {', '.join(interests)}.
        
        Include day-by-day breakdown with activities, costs, transportation, 
        dining, and safety tips."""
        
        return self._generate_completion(prompt, max_tokens=1500)
```

**Key Benefits of Python AI Service:**
- **Asynchronous Processing**: Uses RabbitMQ for background AI tasks
- **Database Integration**: Stores chat history and trip suggestions in MongoDB  
- **Fallback Responses**: Intelligent keyword-based responses when Ollama is unavailable
- **Model Flexibility**: Easy to switch between Llama, CodeLlama, and Mistral models
- **Privacy-First**: All AI processing happens locally
- **Cost-Free**: No API usage fees or rate limits

**Environment Variables:**
```bash
# Replace these
OPENAI_API_KEY=sk-...  # REMOVE

# With these
OLLAMA_URL=http://ollama:11434
```

**Testing the Python AI Service:**
```bash
# Test Ollama connection
python backend/microservices/ai-service/test_ollama_service.py

# Test chat endpoint
curl -X POST http://localhost:8084/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Plan a 3-day solo trip to Paris"}'
```

## 🏗️ Struct Definitions

Add these structs to your service models:

```go
// OpenTripMap structs
type Place struct {
    XID     string  `json:"xid"`
    Name    string  `json:"name"`
    Address string  `json:"address"`
    Rate    int     `json:"rate"`
    Kinds   string  `json:"kinds"`
    Point   Point   `json:"point"`
}

type Point struct {
    Lon float64 `json:"lon"`
    Lat float64 `json:"lat"`
}

// Overpass API structs
type OverpassResult struct {
    Version   float64   `json:"version"`
    Generator string    `json:"generator"`
    Elements  []Element `json:"elements"`
}

type Element struct {
    Type string            `json:"type"`
    ID   int64             `json:"id"`
    Lat  float64           `json:"lat"`
    Lon  float64           `json:"lon"`
    Tags map[string]string `json:"tags"`
}

// OpenRouteService structs
type RouteResult struct {
    Routes []Route `json:"routes"`
}

type Route struct {
    Summary  RouteSummary `json:"summary"`
    Geometry string       `json:"geometry"`
    Segments []Segment    `json:"segments"`
}

type RouteSummary struct {
    Distance float64 `json:"distance"`
    Duration float64 `json:"duration"`
}

// Ollama structs
type OllamaRequest struct {
    Model  string `json:"model"`
    Prompt string `json:"prompt"`
    Stream bool   `json:"stream"`
}

type OllamaResponse struct {
    Model     string `json:"model"`
    Response  string `json:"response"`
    Done      bool   `json:"done"`
    CreatedAt string `json:"created_at"`
}
```

## 🔧 Environment Variables Update

Update your service initialization to use new environment variables:

```go
// OLD
bookingAPIKey := os.Getenv("BOOKING_COM_API_KEY")
theForkAPIKey := os.Getenv("THEFORK_API_KEY")
openAIAPIKey := os.Getenv("OPENAI_API_KEY")
viaMichelinAPIKey := os.Getenv("VIAMICHELIN_API_KEY")

// NEW
openTripMapURL := os.Getenv("OPENTRIPMAP_URL")
overpassURL := os.Getenv("OVERPASS_URL")
ollamaURL := os.Getenv("OLLAMA_URL")
openRouteServiceURL := os.Getenv("OPENROUTESERVICE_URL")
```

## 🧪 Testing

Create integration tests for the new APIs:

```go
func TestOpenTripMapIntegration(t *testing.T) {
    client := &OpenTripMapClient{
        BaseURL: "http://localhost:5000",
    }
    
    accommodations, err := client.SearchAccommodations("Paris", time.Now(), time.Now().AddDate(0, 0, 1))
    assert.NoError(t, err)
    assert.NotEmpty(t, accommodations)
}

func TestOllamaIntegration(t *testing.T) {
    client := &OllamaClient{
        BaseURL: "http://localhost:11434",
    }
    
    response, err := client.GenerateText("What are the top 3 attractions in Paris?")
    assert.NoError(t, err)
    assert.NotEmpty(t, response)
}
```

## 📝 Migration Checklist

- [ ] Update booking-service to use OpenTripMap for accommodations
- [ ] Update booking-service to use Overpass API for restaurants
- [ ] Update ai-service to use Ollama instead of OpenAI
- [ ] Update ai-service to use OpenRouteService instead of ViaMichelin
- [ ] Remove old API key environment variables
- [ ] Add new service URL environment variables
- [ ] Update Docker builds to include new dependencies
- [ ] Test all integrations with new APIs
- [ ] Update API documentation
- [ ] Update error handling for new API responses

## 🚀 Deployment Notes

1. The new services need time to initialize (especially OpenRouteService)
2. Ollama needs models to be pulled after first startup
3. Consider health checks with retries for service dependencies
4. Monitor resource usage as self-hosted services may need more RAM/CPU

## 📚 API Documentation

- [OpenTripMap API Docs](https://opentripmap.io/docs)
- [Overpass API Guide](https://wiki.openstreetmap.org/wiki/Overpass_API)
- [OpenRouteService API Docs](https://openrouteservice.org/dev/#/api-docs)
- [Ollama API Reference](https://github.com/ollama/ollama/blob/main/docs/api.md)
