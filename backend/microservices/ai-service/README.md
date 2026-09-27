# AI Service with Ollama Integration

## Overview
The AI Service is implemented in Python using Flask, providing intelligent travel assistance capabilities for the Solo Travellers platform using **self-hosted Ollama LLM models**.

## Architecture
- **Language**: Python 3.11 with Flask + gunicorn (threaded workers, so a long itinerary generation doesn't block chat)
- **AI Engine**: Ollama (self-hosted LLM), model configurable via `OLLAMA_MODEL`
- **Dependencies**: Ollama API, MongoDB
- **Port**: 8084 (configurable via `AI_SERVICE_PORT`)
- **Communication**: HTTP REST API, called by the gateway. RabbitMQ is not on this request path (see root `FEATURES.md`, open issue 6); `rabbitmq_client.py` only feeds the queue monitor.

## Key Features
1. **Chat Assistant** (`POST /chat`): travel advice using the local LLM, with keyword-based fallback answers when Ollama is unreachable
2. **Itinerary Generation** (`POST /generate-itinerary`): a validated, JSON-mode day-by-day plan with times, costs, tips and recommendations
3. **Recommendations** (`POST /get-recommendations`): suggestions for a location and category (restaurants, attractions, ...)

## Ollama Integration

### Model
`OLLAMA_MODEL` (default `llama3.2:3b`, ~2 GB) is the only model used. See the root `README.md` → "AI model" for sizing it against Docker's memory.

```bash
# Pull the configured model
docker compose exec ollama ollama pull llama3.2:3b

# List available models
docker compose exec ollama ollama list

# Check Ollama status
curl http://localhost:11434/api/tags
```

### CPU performance
Without a GPU, generation throughput is roughly 1-2 tokens/second on a modest laptop. A single day's itinerary (~800 output tokens) can take several minutes; a multi-day trip takes proportionally longer. The service's internal Ollama call timeouts, gunicorn's worker timeout (`docker/Dockerfile`) and nginx's `proxy_read_timeout` (`frontend/nginx.conf`) are all set with headroom above this, so slow answers still complete instead of timing out partway — but plan demos around the wait.

## HTTP API

### Health Check
```
GET /health
```

### Chat
```
POST /chat
Content-Type: application/json

{
  "message": "I need help with travel planning",
  "user_id": "...",
  "context": {},
  "trip_id": "..."
}
```
Response includes `"source": "model"` or `"source": "fallback"` so the client can tell whether the answer came from the LLM or a canned response.

### Generate itinerary
```
POST /generate-itinerary
Content-Type: application/json

{
  "destination": "Paris",
  "duration": 7,
  "startDate": "2026-06-01",
  "endDate": "2026-06-07",
  "budgetAmount": 2000,
  "budgetCurrency": "USD",
  "interests": ["culture", "food", "art"],
  "travelStyle": "relaxed"
}
```
Returns 503 if the model can't run at all, 502 if it ran but produced no usable plan after retrying.

### Get recommendations
```
POST /get-recommendations
Content-Type: application/json

{
  "location": "Paris",
  "category": "restaurants",
  "preferences": ["budget-friendly"]
}
```

## Configuration

### Environment Variables
- `OLLAMA_URL`: Ollama API URL (default: http://localhost:11434)
- `OLLAMA_MODEL`: model name (default: llama3.2:3b)
- `MONGODB_URI`: MongoDB connection string
- `RABBITMQ_URI`: RabbitMQ connection string (queue monitoring only)
- `PORT`: Service port (default: 8084)

### Database Collections
- `chat_messages`: stores chat conversations
- `trip_suggestions`: stores generated itineraries

## Fallback Behavior
When Ollama is unavailable or a generation attempt exhausts its timeout:
- Chat falls back to keyword-matched canned answers, flagged `"source": "fallback"`
- Itinerary/recommendation requests return an honest error (503/502) rather than fabricated data

## Files Structure
```
ai-service/
├── app/
│   ├── main.py            # Flask application and HTTP routes
│   ├── ollama_client.py   # Ollama LLM integration (chat, itinerary, recommendations)
│   ├── itinerary.py       # Prompt building and response validation (no Flask/Ollama imports)
│   ├── database.py        # MongoDB operations
│   └── rabbitmq_client.py # RabbitMQ queue monitor (not on the request path)
├── docker/
│   └── Dockerfile         # Docker container configuration
├── requirements.txt       # Python dependencies
├── tests/                 # unittest suite (stubbed Ollama and Mongo, no model needed)
└── README.md              # This file
```

## Testing
See the root `README.md` → Development for the exact command that runs `tests/` inside the built image (no model or live Ollama needed).

To run the service locally against a real Ollama:
```bash
cd backend/microservices/ai-service
pip install -r requirements.txt

export OLLAMA_URL=http://localhost:11434
export MONGODB_URI=mongodb://localhost:27017
export RABBITMQ_URI=amqp://guest:guest@localhost:5672/

python -m app.main
```

## Troubleshooting

### Ollama connection issues
```bash
# Check if Ollama is running
curl http://localhost:11434/api/tags

# Check available models
docker compose exec ollama ollama list

# Pull the configured model
docker compose exec ollama ollama pull llama3.2:3b
```

### Performance
- Match `OLLAMA_MODEL` to what actually fits in Docker's memory (root README → "AI model"); a model that doesn't fit fails fast with a clear error instead of taking down the container.
- On CPU-only hardware, expect itinerary generation to take minutes, not seconds — see "CPU performance" above.
