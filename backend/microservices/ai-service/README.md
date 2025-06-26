# AI Service Integration Guide

## Overview
The AI Service is implemented in Python using Flask, providing intelligent travel assistance capabilities for the Solo Travellers platform.

## Architecture
- **Language**: Python 3.11 with Flask
- **Dependencies**: OpenAI API, MongoDB, RabbitMQ
- **Port**: 8084 (configurable via AI_SERVICE_PORT)
- **Communication**: RabbitMQ message broker + HTTP REST API

## Key Features
1. **Chat Assistant**: Provides travel advice and recommendations
2. **Itinerary Generation**: Creates personalized travel itineraries
3. **Recommendations**: Suggests accommodations, restaurants, and activities
4. **Trip Optimization**: Optimizes existing trip plans
5. **Preference Analysis**: Analyzes user behavior and preferences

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
- `OPENAI_API_KEY`: OpenAI API key for AI functionality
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
When OpenAI API is unavailable:
- Provides intelligent fallback responses
- Uses basic recommendation templates
- Maintains service availability

## Development Notes
- Modular architecture with separate clients for OpenAI, MongoDB, and RabbitMQ
- Comprehensive error handling and logging
- Docker-ready with health checks
- Graceful shutdown handling
- Thread-safe RabbitMQ consumer

## Files Structure
```
ai-service/
├── app/
│   ├── main.py           # Flask application and AI service orchestration
│   ├── openai_client.py  # OpenAI API integration
│   ├── database.py       # MongoDB operations
│   └── rabbitmq_client.py # RabbitMQ messaging
├── docker/
│   └── Dockerfile        # Docker container configuration
├── requirements.txt      # Python dependencies
└── test_service.py      # Service structure validation
```

## Testing
Run the service locally:
```bash
cd backend/microservices/ai-service
pip install -r requirements.txt
python app/main.py
```

Build and run with Docker:
```bash
docker build -f docker/Dockerfile -t ai-service .
docker run -p 8084:8084 ai-service
```
