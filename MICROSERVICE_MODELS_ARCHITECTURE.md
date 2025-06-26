# Microservice Architecture: Models Distribution

## ✅ CORRECTED: Each Microservice Owns Its Models

The architecture has been corrected to follow proper microservice principles where each service owns and manages its own data models and business logic.

## 🏗️ Service-Specific Models

### 1. User Service (`/backend/microservices/user-service/`)
**Models Location**: `api/models/user.go`
**Owns**:
- `User` - Complete user entity
- `UserProfile` - Public user profile
- `LoginRequest` - Authentication request
- `RegisterRequest` - Registration request
- `UpdateProfileRequest` - Profile update request

**Responsibilities**:
- User registration and authentication
- Profile management
- User preferences
- Avatar handling

### 2. Trip Service (`/backend/microservices/trip-service/`)
**Models Location**: `api/models/trip.go`
**Owns**:
- `Trip` - Travel itinerary entity
- `ItineraryItem` - Individual trip items
- `Location` - Geographical data
- `BookingInfo` - Booking references
- `Destination` - Travel destinations
- `Place` - Points of interest
- `CreateTripRequest`, `UpdateTripRequest`, `AddItineraryItemRequest`
- `SearchRequest` - Destination search

**Responsibilities**:
- Trip planning and management
- Itinerary creation and updates
- Destination discovery
- Place recommendations
- Trip search functionality

### 3. Booking Service (`/backend/microservices/booking-service/`)
**Models Location**: `api/models/booking.go`
**Owns**:
- `Booking` - Booking entity
- `Hotel` - Hotel information
- `Restaurant` - Restaurant information
- `HotelBookingRequest`, `RestaurantBookingRequest`
- `BookingResponse` - Booking confirmations
- `Location` - Geographical data (service-specific)

**Responsibilities**:
- Hotel bookings via Booking.com API
- Restaurant reservations via TheFork API
- Booking management and cancellation
- Provider integrations

### 4. AI Service (`/backend/microservices/ai-service/`)
**Models Location**: `app/` (Python modules)
**Owns**:
- Python data structures for AI processing
- OpenAI API integration models
- Chat conversation models
- Itinerary generation models
- Recommendation models

**Responsibilities**:
- AI-powered travel assistance
- Itinerary generation
- Travel recommendations
- Chat responses
- User preference analysis

### 5. Gateway Service (`/backend/microservices/gateway-service/`)
**Models Location**: `api/models/models.go`
**Owns ONLY**:
- `APIResponse` - Standard API response format
- `PaginatedResponse` - Paginated responses
- `HealthCheckResponse` - Health check format
- `MessageRequest/Response` - RabbitMQ message wrappers

**Responsibilities**:
- Request routing and authentication
- Rate limiting and CORS
- Request/response formatting
- Load balancing
- API versioning

## 🔄 Communication Flow

### Correct Architecture
```
Frontend Request
       ↓
Gateway Service (Routing Only)
       ↓
RabbitMQ Message
       ↓
Target Microservice (Owns Models & Logic)
       ↓
MongoDB (Service-specific collections)
```

### Service Independence
- ✅ **User Service**: Manages `users` collection
- ✅ **Trip Service**: Manages `trips`, `destinations`, `places` collections
- ✅ **Booking Service**: Manages `bookings` collection
- ✅ **AI Service**: Manages `chat_messages`, `trip_suggestions`, `recommendations` collections

## 📁 Updated File Structure

```
backend/microservices/
├── gateway-service/
│   └── api/
│       ├── controllers/          # Routing controllers (no business logic)
│       │   ├── ai_controller.go
│       │   ├── booking_controller.go
│       │   ├── trip_controller.go
│       │   └── user_controller.go
│       └── models/
│           └── models.go         # Only API response DTOs
├── user-service/
│   └── api/
│       ├── controllers/
│       │   └── user_controller.go # User business logic
│       └── models/
│           └── user.go           # User-specific models
├── trip-service/
│   └── api/
│       ├── controllers/
│       │   └── trip_controller.go # Trip business logic
│       └── models/
│           └── trip.go           # Trip-specific models
├── booking-service/
│   └── api/
│       ├── controllers/
│       │   └── booking_controller.go # Booking business logic
│       └── models/
│           └── booking.go        # Booking-specific models
└── ai-service/
    └── app/
        ├── main.py               # Flask app with AI logic
        ├── openai_client.py      # AI models and logic
        ├── database.py           # AI data persistence
        └── rabbitmq_client.py    # AI message handling
```

## 🔧 Import Corrections Made

### Before (Incorrect)
```go
// user-service importing gateway models ❌
import "solo-travellers-backend/microservices/gateway-service/api/models"

// trip-service importing gateway models ❌
import "solo-travellers-backend/microservices/gateway-service/api/models"
```

### After (Correct)
```go
// user-service imports its own models ✅
import "solo-travellers-backend/microservices/user-service/api/models"

// trip-service imports its own models ✅
import "solo-travellers-backend/microservices/trip-service/api/models"

// booking-service imports its own models ✅
import "solo-travellers-backend/microservices/booking-service/api/models"
```

## 🎯 Benefits of This Architecture

### 1. **Service Independence**
- Each service can evolve its models independently
- No shared dependencies between business services
- Clear service boundaries

### 2. **Scalability**
- Services can be scaled independently
- Database schemas are service-specific
- Technology choices per service (Go vs Python)

### 3. **Maintainability**
- Clear responsibility boundaries
- Easier to debug and test
- Reduced coupling between services

### 4. **Development Efficiency**
- Teams can work on services independently
- Faster deployment cycles
- Clear API contracts

## 🚀 Deployment Status

All microservices now have:
- ✅ **Correct model imports**
- ✅ **Service-specific models**
- ✅ **Independent business logic**
- ✅ **Proper controller separation**
- ✅ **Clean gateway routing**

The architecture now follows microservice best practices with proper separation of concerns and data ownership.
