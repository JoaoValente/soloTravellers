# AI Service with Ollama Integration

## Overview
The AI Service is implemented in Python using Flask, providing intelligent travel assistance capabilities for the Solo Travellers platform using **self-hosted Ollama LLM models**.

## Architecture
- **Language**: Python 3.11 with Flask
- **AI Engine**: Ollama (self-hosted LLM: Llama 3.1, CodeLlama, Mistral)
- **Dependencies**: Ollama API, MongoDB, RabbitMQ
- **Port**: 8084 (configurable via AI_SERVICE_PORT)
- **Communication**: RabbitMQ message broker + HTTP REST API

## Key Features
1. **Chat Assistant**: Provides travel advice using local LLM models
2. **Itinerary Generation**: Creates personalized travel itineraries
3. **Recommendations**: Suggests accommodations, restaurants, and activities
4. **Trip Optimization**: Optimizes existing trip plans
5. **Preference Analysis**: Analyzes user behavior and preferences
6. **Privacy-First**: All AI processing happens locally with Ollama

## Ollama Integration

### Supported Models
- **llama3.1:8b** - Primary conversational model (default)
- **codellama:7b** - For structured data and JSON responses
- **mistral:7b** - Alternative model for diverse responses

### Model Management
```bash
# Download models
docker-compose exec ollama ollama pull llama3.1:8b
docker-compose exec ollama ollama pull codellama:7b
docker-compose exec ollama ollama pull mistral:7b

# List available models
docker-compose exec ollama ollama list

# Check Ollama status
curl http://localhost:11434/api/tags
```

## Integration with Gateway Service

### RabbitMQ Message Flow
The Gateway Service publishes messages to the `ai_queue` with the following structure:

```json
{
  "action": "chat_message|generate_itinerary|get_recommendations|analyze_preferences|optimize_trip",
  "data": {
    "user_id": "user_id_here",
    "message": "user_message",
    "context": {...}
  }
}
```

### Supported Actions

#### 1. Chat Message
```json
{
  "action": "chat_message",
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "message": "I need help planning a trip to Paris",
    "type": "general",
    "context": {}
  }
}
```

#### 2. Generate Itinerary
```json
{
  "action": "generate_itinerary",
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "destination": "Paris",
    "duration": 7,
    "budget": 2000,
    "interests": ["culture", "food", "art"]
  }
}
```

#### 3. Get Recommendations
```json
{
  "action": "get_recommendations",
  "data": {
    "user_id": "507f1f77bcf86cd799439011",
    "location": "Paris",
    "category": "restaurants",
    "budget": 100
  }
}
```

## Configuration

### Environment Variables
- `OLLAMA_URL`: Ollama API URL (default: http://localhost:11434)
- `MONGODB_URI`: MongoDB connection string
- `RABBITMQ_URI`: RabbitMQ connection string
- `PORT`: Service port (default: 8084)

### Database Collections
- `chat_messages`: Stores chat conversations
- `trip_suggestions`: Stores generated itineraries
- `recommendations`: Stores recommendation data
- `user_preferences`: Stores analyzed user preferences
- `optimized_trips`: Stores optimized trip data

## API Endpoints

### Health Check
```
GET /health
```

### Direct Chat (Testing)
```
POST /chat
Content-Type: application/json

{
  "message": "I need help with travel planning",
  "context": {}
}
```

## Fallback Behavior
When Ollama is unavailable:
- Provides intelligent fallback responses based on keywords
- Uses basic recommendation templates
- Maintains service availability
- No external API dependencies or data leakage

## Benefits of Ollama Integration
- **Privacy**: All AI processing happens locally
- **Cost-Effective**: No API usage fees or rate limits
- **Performance**: Local processing can be faster than remote APIs
- **Customization**: Full control over model selection and parameters
- **Offline Capable**: Works without internet connectivity

## Development Notes
- Modular architecture with separate clients for Ollama, MongoDB, and RabbitMQ
- Comprehensive error handling and logging
- Docker-ready with health checks
- Graceful shutdown handling
- Thread-safe RabbitMQ consumer
- Local AI processing for enhanced privacy

## Files Structure
```
ai-service/
├── app/
│   ├── main.py            # Flask application and AI service orchestration
│   ├── ollama_client.py   # Ollama LLM integration
│   ├── database.py        # MongoDB operations
│   └── rabbitmq_client.py # RabbitMQ messaging
├── docker/
│   └── Dockerfile         # Docker container configuration
├── requirements.txt       # Python dependencies
├── test_ollama_service.py # Ollama integration tests
└── README.md             # This file
```

## Testing
Run the service locally:
```bash
cd backend/microservices/ai-service
pip install -r requirements.txt

# Set environment variables
export OLLAMA_URL=http://localhost:11434
export MONGODB_URI=mongodb://localhost:27017
export RABBITMQ_URI=amqp://guest:guest@localhost:5672/

python app/main.py
```

Test Ollama integration:
```bash
python test_ollama_service.py
```

Build and run with Docker:
```bash
docker build -f docker/Dockerfile -t ai-service .
docker run -p 8084:8084 \
  -e OLLAMA_URL=http://ollama:11434 \
  -e MONGODB_URI=mongodb://mongodb:27017 \
  -e RABBITMQ_URI=amqp://guest:guest@rabbitmq:5672/ \
  ai-service
```

## Troubleshooting

### Ollama Connection Issues
```bash
# Check if Ollama is running
curl http://localhost:11434/api/tags

# Check available models
docker-compose exec ollama ollama list

# Pull required models
docker-compose exec ollama ollama pull llama3.1:8b
```

### Performance Optimization
- **Memory**: Ensure Docker has at least 8GB RAM allocated
- **GPU**: Enable GPU acceleration for faster inference (optional)
- **Models**: Use smaller models (7B) for faster responses, larger (13B+) for better quality
