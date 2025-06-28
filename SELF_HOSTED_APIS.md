# Self-Hosted API Alternatives Setup

This project now uses self-hosted alternatives to commercial APIs, providing better privacy, control, and cost efficiency.

## API Replacements

### 🏨 Hotels & Accommodations (Booking.com → OpenTripMap)
- **Service**: OpenTripMap API (via nginx proxy)
- **URL**: http://localhost:5000
- **Features**: Hotels, hostels, accommodations worldwide
- **Data Source**: OpenTripMap public API + OpenStreetMap

### 🍽️ Restaurants (TheFork → OpenTripMap + Overpass)
- **Service**: OpenTripMap + Overpass API
- **URLs**: 
  - OpenTripMap: http://localhost:5000
  - Overpass: http://localhost:12345
- **Features**: Restaurants, cafes, food venues
- **Data Source**: OpenStreetMap

### 🗺️ Routing & Directions (ViaMichelin → OpenRouteService)
- **Service**: OpenRouteService
- **URL**: http://localhost:8090
- **Features**: Routing, directions, travel time calculations
- **Data Source**: OpenStreetMap

### 🤖 AI/LLM (OpenAI → Ollama)
- **Service**: Ollama
- **URL**: http://localhost:11434
- **Web UI**: http://localhost:3000
- **Models**: Llama 3.1, Mistral, CodeLlama
- **Features**: GPT-4 class language model capabilities

## Quick Start

1. **Start all services**:
   ```bash
   docker-compose up -d
   ```

2. **Download and setup Ollama models**:
   ```bash
   # Wait for Ollama to start, then download models
   docker-compose exec ollama ollama pull llama3.1:8b
   docker-compose exec ollama ollama pull codellama:7b
   ```

3. **Verify services**:
   ```bash
   # Check OpenTripMap proxy
   curl http://localhost:5000/health
   
   # Check OpenRouteService (may take 15-30 mins on first start)
   curl http://localhost:8090/ors/v2/health
   
   # Check Ollama
   curl http://localhost:11434/api/tags
   
   # Check Overpass API
   curl http://localhost:12345/api/status
   ```

## Service Endpoints

### OpenTripMap API (Proxy)
```bash
# Search for hotels in Paris (proxied to public API)
curl "http://localhost:5000/places/geoname?name=Paris&kinds=accomodations"

# Get place details
curl "http://localhost:5000/places/xid/{place_id}"
```

### Overpass API (for restaurants)
```bash
# Find restaurants in an area
curl -X POST http://localhost:12345/api/interpreter \
  -d '[out:json][timeout:25];
      (node["amenity"="restaurant"](48.8566,2.3522,48.8766,2.3722););
      out;'
```

### OpenRouteService
```bash
# Get directions
curl -X POST http://localhost:8090/ors/v2/directions/driving-car \
  -H "Content-Type: application/json" \
  -d '{
    "coordinates":[[8.681495,49.41461],[8.687872,49.420318]]
  }'
```

### Ollama LLM
```bash
# Generate text
curl -X POST http://localhost:11434/api/generate \
  -H "Content-Type: application/json" \
  -d '{
    "model": "llama3.1:8b",
    "prompt": "Plan a 3-day trip to Paris for solo travelers",
    "stream": false
  }'
```

## Environment Variables

Update your `.env` file to remove the old API keys and add new configurations:

```env
# Remove these (no longer needed)
# BOOKING_COM_API_KEY=
# THEFORK_API_KEY=
# VIAMICHELIN_API_KEY=
# OPENAI_API_KEY=

# Add these new endpoints
OPENTRIPMAP_URL=http://opentripmap:5000
OVERPASS_URL=http://overpass:80/api/interpreter
OPENROUTESERVICE_URL=http://openrouteservice:8080
OLLAMA_URL=http://ollama:11434
```

## Backend Integration

The services have been updated to use the new endpoints:

- **booking-service**: Now uses OpenTripMap and Overpass for accommodation and restaurant data
- **ai-service**: Now uses Ollama instead of OpenAI, and OpenRouteService instead of ViaMichelin

## Data Sources & Accuracy

- **OpenTripMap**: Community-curated POI database, good coverage worldwide
- **OpenStreetMap**: Crowd-sourced mapping data, excellent coverage in urban areas
- **OpenRouteService**: OSM-based routing, comparable to commercial services
- **Ollama Models**: Llama 3.1 8B provides GPT-4 class performance for most tasks

## Performance Considerations

- **Initial Setup**: First startup may take 10-30 minutes as services download and process data
- **Resource Usage**: Recommended minimum 8GB RAM, 4 CPU cores for optimal performance
- **Storage**: Plan for 20-50GB storage for all data and models
- **GPU**: Optional but recommended for faster LLM inference

## Troubleshooting

### Services not starting
```bash
# Check logs
docker-compose logs [service-name]

# Restart specific service
docker-compose restart [service-name]
```

### Ollama models not loading
```bash
# Check available models
docker exec -it solo-travellers-ollama-1 ollama list

# Pull model manually
docker exec -it solo-travellers-ollama-1 ollama pull llama3.1:8b
```

### OpenRouteService taking too long
```bash
# Check build progress
docker-compose logs openrouteservice
```

The service needs to build routing graphs on first startup, which can take 15-30 minutes.

## Benefits

✅ **Cost**: No API usage fees  
✅ **Privacy**: Data stays on your infrastructure  
✅ **Customization**: Full control over data sources and processing  
✅ **Reliability**: No external API rate limits or outages  
✅ **Performance**: Local processing can be faster than remote APIs
