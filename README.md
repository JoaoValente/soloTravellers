# Solo Travellers Platform 🌍

A comprehensive platform for solo travelers to plan trips, connect with others, and discover amazing destinations. Built with modern technologies, microservices architecture, and **100% self-hosted APIs** for complete privacy and control.

## 🚀 Features

### Frontend (Angular)
- **Modern UI**: Sleek, responsive design with Bootstrap CSS
- **Trip Planning**: Interactive trip planner with integrated maps
- **AI Chat**: Self-hosted LLM-powered travel assistant (Llama 3.1, Mistral)
- **Discovery**: Explore destinations and connect with other travelers
- **Booking Integration**: Hotels, restaurants, and activities via self-hosted APIs
- **Profile Management**: User profiles with interests and travel history
- **Privacy-First**: All data processing happens locally

### Backend (Go Microservices + Python AI Service)
- **Gateway Service**: API gateway with routing and authentication (Go)
- **User Service**: User management and profiles (Go)
- **Trip Service**: Trip planning and management (Go)
- **Booking Service**: Integration with self-hosted travel APIs (Go)
- **AI Service**: Local LLM integration for travel assistance (Python + Ollama)
- **RabbitMQ Service**: Message queue management and monitoring (Go)

### Infrastructure
- **MongoDB**: Document database for flexible data storage
- **RabbitMQ**: Message broker for microservices communication
- **Docker**: Containerized deployment with full self-hosting
- **Self-Hosted APIs**: Complete replacement of commercial APIs
  - **OpenTripMap**: Hotels, POIs, attractions (replaces Booking.com)
  - **Overpass API**: Restaurant data from OpenStreetMap (replaces TheFork)
  - **OpenRouteService**: Routing and directions (replaces ViaMichelin)
  - **Ollama**: Local LLM with GPT-4 class models (replaces OpenAI)

## 🏗️ Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│                 │    │                  │    │                 │
│    Frontend     │────│  Gateway Service │────│  Microservices  │
│   (Angular)     │    │    (Port 8080)   │    │                 │
│                 │    │                  │    │                 │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │                        │
                                │                        │
                       ┌────────▼────────┐      ┌────────▼────────┐
                       │                 │      │                 │
                       │    RabbitMQ     │      │    MongoDB      │
                       │  Message Broker │      │    Database     │
                       │                 │      │                 │
                       └─────────────────┘      └─────────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                        Self-Hosted APIs                            │
├─────────────────┬─────────────────┬─────────────────┬─────────────────┤
│   OpenTripMap   │  Overpass API   │ OpenRouteService│     Ollama      │
│  Hotels & POIs  │  Restaurants    │ Routing & Maps  │ LLM (AI Chat)   │
│   (Port 5000)   │  (Port 12345)   │  (Port 8080)    │ (Port 11434)    │
└─────────────────┴─────────────────┴─────────────────┴─────────────────┘
```

### Microservices Communication
- **API Gateway**: Validates the caller's JWT, then reverse-proxies to the user, trip, booking and AI services over HTTP, passing the user's ID in `X-User-ID`
- **Services**: Each Go service exposes REST endpoints backed by its own service layer; the AI service is Flask
- **Database**: Shared MongoDB with service-specific collections
- **RabbitMQ**: Not on the request path; used only by the queue monitor and the AI service's optional `ai_queue` consumer

## 🛠️ Technology Stack

### Frontend
- **Angular 18**: Modern web framework
- **Bootstrap 5**: UI components and responsive design
- **Google Maps API**: Interactive maps and location services
- **Font Awesome**: Icons and UI elements
- **Leaflet**: Alternative mapping solution

### Backend
- **Go 1.24**: High-performance backend language for microservices
- **Gin**: HTTP web framework for Go services
- **MongoDB Driver**: Database connectivity
- **RabbitMQ**: Message broker with Go clients
- **JWT**: Authentication and authorization
- **Docker**: Full containerization and orchestration

### Self-Hosted APIs (No External Dependencies!)
- **OpenTripMap**: POI database for hotels, attractions, restaurants
- **Overpass API**: OpenStreetMap query engine for local business data
- **OpenRouteService**: Routing engine with driving, walking, cycling directions
- **Ollama**: Local LLM server running Llama 3.1, Mistral, and CodeLlama models
- **PostgreSQL**: Database backend for OpenTripMap

### Optional External APIs
- **Google Maps**: Maps and location services (optional, can use OpenStreetMap)
- **External map tiles**: Can be replaced with self-hosted tile servers

## ✨ Why Self-Hosted?

This platform is designed with **privacy**, **cost-efficiency**, and **independence** in mind:

- **🔒 Complete Privacy**: All your travel data stays on your infrastructure
- **💰 Zero API Costs**: No usage fees, rate limits, or subscription costs
- **🚀 Better Performance**: Local processing eliminates network latency
- **🎛️ Full Control**: Customize data sources and processing logic
- **🌐 Offline Capable**: Core functionality works without internet
- **📈 Scalable**: Scale services based on your needs, not vendor limits

## 🚀 Quick Start

### Prerequisites
- Docker and Docker Compose
- Node.js 18+ (for local development)
- Go 1.24+ (for local development)

### 1. Clone the Repository
```bash
git clone https://github.com/yourusername/solo-travellers.git
cd solo-travellers
```

### 2. Setup Environment
```bash
# Create environment file
cp .env.example .env

# Build and start all services
docker-compose up --build -d
```

### 3. Initialize Self-Hosted Services
```bash
# Setup LLM models (after Ollama container is running)
./setup-ollama.sh

# Or manually:
docker-compose exec ollama ollama pull llama3.1:8b
docker-compose exec ollama ollama pull mistral:7b
docker-compose exec ollama ollama pull codellama:7b

# Verify all services are healthy
docker-compose ps
```

### 4. Configure Optional APIs (if needed)
Edit the `.env` file and add optional API keys:
```env
# Optional: Google Maps (can use OpenStreetMap instead)
GOOGLE_MAPS_API_KEY=your_google_maps_api_key_here
```

### 5. Access the Application
- **Frontend**: http://localhost:4200
- **API Gateway**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)
- **MongoDB Express**: http://localhost:8086 (admin/pass)
- **Ollama Web UI**: http://localhost:3000
- **OpenTripMap**: http://localhost:5000
- **OpenRouteService**: http://localhost:8090/ors

## 📋 Development Commands

### Start Development Environment
```bash
# Start all services in development mode
docker-compose up -d

# Follow logs for all services
docker-compose logs -f
```

### Setup Self-Hosted Services
```bash
# Initialize LLM models (after Ollama is running)
./setup-ollama.sh

# Or manually:
docker-compose exec ollama ollama pull llama3.1:8b
docker-compose exec ollama ollama pull mistral:7b
docker-compose exec ollama ollama pull codellama:7b

# Check service health
docker-compose ps
curl -f http://localhost:8080/health || echo "Gateway not ready"
curl -f http://localhost:11434/api/tags || echo "Ollama not ready"
```

### View Logs
```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f gateway-service
docker-compose logs -f ollama
docker-compose logs -f opentripmap
```

### Stop Services
```bash
docker-compose down
```

### Clean Everything
```bash
# Stop and remove containers, networks, volumes
docker-compose down -v
docker system prune -f
```

### Build and Test Individual Services
```bash
# Backend services
cd backend
go mod tidy
go build -o bin/gateway ./microservices/gateway-service/api/cmd/main.go

# Frontend
cd frontend
npm install --legacy-peer-deps
npm run build
```

## 🗂️ Project Structure

```
solo-travellers/
├── frontend/                 # Angular frontend application
│   ├── src/
│   │   ├── app/
│   │   │   ├── components/   # Reusable components
│   │   │   ├── pages/        # Page components
│   │   │   └── services/     # Angular services
│   │   └── styles.css        # Global styles
│   ├── Dockerfile           # Frontend container
│   └── nginx.conf           # Nginx configuration
├── backend/                 # Go backend services
│   ├── shared/              # Shared utilities
│   │   ├── mongodb/         # MongoDB client
│   │   └── rabbitmq/        # RabbitMQ client
│   └── microservices/       # Individual services
│       ├── gateway-service/ # API Gateway
│       ├── user-service/    # User management
│       ├── trip-service/    # Trip planning
│       ├── booking-service/ # Self-hosted booking APIs
│       ├── ai-service/      # Local LLM integration
│       └── rabbitmq-service/# Queue management
├── docker-compose.yml       # Service orchestration
├── .env.example            # Environment template
├── SELF_HOSTED_APIS.md     # Self-hosted API documentation
├── BACKEND_MIGRATION.md    # Code migration guide
└── README.md               # This file
```

## 🔧 API Endpoints

### Gateway Service (Port 8080)
All routes are under `/api/v1` and need `Authorization: Bearer <jwt>` unless marked public.

- `GET /health` - Health check (public)
- `POST /users/register`, `POST /users/login` - Create an account / sign in; both return a JWT (public)
- `GET|PUT|DELETE /users/profile`, `PUT /users/password`, `GET /users/search`
- `GET|POST /trips`, `GET|PUT|DELETE /trips/:id`, `POST /trips/:id/itinerary`, `GET /trips/search`, `GET /trips/stats`
- `GET /discover/destinations`, `POST /discover/search`, `GET /discover/places/:city` (public)
- `GET|POST /bookings/...` - Hotels, restaurants, search, confirm, cancel, stats
- `POST /ai/chat`, `POST /ai/generate-itinerary`, `POST /ai/get-recommendations`
- `GET /map/*` - Still mock data

### Self-Hosted API Services
- **OpenTripMap**: Port 5000 - Hotels, POIs, attractions
- **Overpass API**: Port 12345 - Restaurant and venue data
- **OpenRouteService**: Port 8090/ors - Routing and directions
- **Ollama**: Port 11434 - Local LLM API
- **Ollama Web UI**: Port 3000 - Model management interface

### Backend Microservices
- **User Service**: Port 8081
- **Trip Service**: Port 8082  
- **Booking Service**: Port 8083
- **AI Service**: Port 8084
- **RabbitMQ Service**: Port 8085

## 🧪 Testing

### Frontend Testing
```bash
cd frontend
npm test              # Unit tests
npm run e2e           # End-to-end tests
```

### Backend Testing
```bash
cd backend
go test ./...         # Run all tests
```

### Integration Testing
```bash
# Start services and run integration tests
docker-compose -f docker-compose.test.yml up --abort-on-container-exit
```

## 🚀 Deployment

### Production Build
```bash
# Build all services
docker-compose -f docker-compose.prod.yml build

# Deploy
docker-compose -f docker-compose.prod.yml up -d
```

### Environment Variables
Key environment variables for production:
- `GIN_MODE=release`
- `MONGODB_URI=mongodb://production-server:27017`
- `RABBITMQ_URI=amqp://user:pass@production-rabbitmq:5672/`
- `JWT_SECRET=secure-production-secret`
- `OPENTRIPMAP_URL=http://opentripmap:5000`
- `OVERPASS_URL=http://overpass:80/api/interpreter`
- `OPENROUTESERVICE_URL=http://openrouteservice:8080`
- `OLLAMA_URL=http://ollama:11434`

## 🔐 Security

- JWT-based authentication
- CORS configuration  
- Input validation and sanitization
- Local data processing (enhanced privacy)
- No external API dependencies for core functionality
- Self-hosted LLM (no data sent to third parties)
- Rate limiting (planned)
- HTTPS in production (planned)

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Troubleshooting

### Common Issues

**Services not starting:**
- Ensure Docker is running
- Check port availability  
- Review logs: `docker-compose logs -f [service-name]`
- Check service status: `docker-compose ps`

**Self-hosted APIs not responding:**
- OpenTripMap may need time to initialize on first startup
- OpenRouteService builds routing graphs (15-30 minutes first time)
- Overpass API downloads OSM data on initialization
- Check individual service logs for details

**LLM/Ollama issues:**
- Models need to be downloaded: `docker-compose exec ollama ollama pull llama3.1:8b`
- Check available models: `curl http://localhost:11434/api/tags`
- Ensure sufficient RAM (8GB+ recommended)
- GPU support improves performance but not required

**Database connection issues:**
- Verify MongoDB is running: `docker-compose ps mongodb`
- Check connection string in `.env`

**API keys not working:**
- Most functionality works without external API keys
- Google Maps is optional (can use OpenStreetMap)
- Restart services after updating environment variables

**Frontend build issues:**
- Use `--legacy-peer-deps` flag with npm
- Clear node_modules and reinstall
- Bootstrap 5 provides complete UI styling

**Performance issues:**
- Allocate more RAM to Docker (8GB+ recommended)
- Consider SSD storage for database and models
- GPU acceleration helps with LLM performance

### Getting Help
- Check the logs: `docker-compose logs -f`
- Check service status: `docker-compose ps`
- Review self-hosted API docs: `SELF_HOSTED_APIS.md`
- Check migration guide: `BACKEND_MIGRATION.md`
- Open an issue on GitHub
- Review the troubleshooting section above

## 📚 Additional Documentation

- **[SELF_HOSTED_APIS.md](SELF_HOSTED_APIS.md)** - Complete guide to self-hosted API setup and usage
- **[BACKEND_MIGRATION.md](BACKEND_MIGRATION.md)** - Code examples for migrating from commercial APIs

---

Built with ❤️ for solo travelers around the world 🌍  
**100% Self-Hosted • Privacy-First • Cost-Free** 🔒