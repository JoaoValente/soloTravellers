# Solo Travellers Platform 🌍

A comprehensive platform for solo travelers to plan trips, connect with others, and discover amazing destinations. Built with modern technologies and microservices architecture.

## 🚀 Features

### Frontend (Angular)
- **Modern UI**: Sleek, responsive design with Bootstrap CSS
- **Trip Planning**: Interactive trip planner with Google Maps integration
- **AI Chat**: ChatGPT-powered travel assistant
- **Discovery**: Explore destinations and connect with other travelers
- **Booking Integration**: Hotels (Booking.com), restaurants (TheFork), and activities
- **Profile Management**: User profiles with interests and travel history

### Backend (Go Microservices + Python AI)
- **Gateway Service**: API gateway with routing and authentication
- **User Service**: User management and profiles
- **Trip Service**: Trip planning and management
- **Booking Service**: Integration with booking platforms
- **AI Service**: Flask-based AI service with OpenAI integration for travel assistance
- **RabbitMQ Service**: Message queue management and monitoring

### Infrastructure
- **MongoDB**: Document database for flexible data storage
- **RabbitMQ**: Message broker for microservices communication
- **Docker**: Containerized deployment
- **Nginx**: Reverse proxy and static file serving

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
```

### Microservices Communication
- **API Gateway**: Routes requests to appropriate microservices
- **Message Queue**: Asynchronous processing via RabbitMQ
- **Database**: Shared MongoDB with service-specific collections

## 🛠️ Technology Stack

### Frontend
- **Angular 18**: Modern web framework
- **Bootstrap 5**: UI components and responsive design
- **Google Maps API**: Interactive maps and location services
- **Font Awesome**: Icons and UI elements
- **Leaflet**: Alternative mapping solution

### Backend
- **Go 1.24**: High-performance backend language for microservices
- **Python 3.11**: AI service implementation with Flask
- **Gin**: HTTP web framework for Go services
- **Flask**: Python web framework for AI service
- **MongoDB Driver**: Database connectivity (Go and Python)
- **RabbitMQ**: Message broker (Go and Python clients)
- **JWT**: Authentication and authorization
- **Docker**: Containerization

### External APIs
- **OpenAI/ChatGPT**: AI-powered travel assistance
- **Google Maps**: Maps and location services
- **Booking.com**: Hotel reservations
- **TheFork**: Restaurant bookings
- **ViaMichelin**: Route planning and navigation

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
# Run the setup script
./scripts/setup.sh
```

This will:
- Create a `.env` file from `.env.example`
- Build and start all services
- Verify service health

### 3. Configure API Keys
Edit the `.env` file and add your API keys:
```env
OPENAI_API_KEY=your_openai_api_key_here
GOOGLE_MAPS_API_KEY=your_google_maps_api_key_here
BOOKING_COM_API_KEY=your_booking_com_api_key_here
THEFORK_API_KEY=your_thefork_api_key_here
```

### 4. Access the Application
- **Frontend**: http://localhost:4200
- **API Gateway**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672 (guest/guest)
- **MongoDB Express**: http://localhost:8086 (admin/pass)

## 📋 Development Commands

### Start Development Environment
```bash
./scripts/dev.sh
```

### View Logs
```bash
# All services
./scripts/logs.sh

# Specific service
./scripts/logs.sh gateway-service
```

### Stop Services
```bash
docker-compose down
```

### Clean Everything
```bash
./scripts/clean.sh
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
│       ├── booking-service/ # Booking integration
│       ├── ai-service/      # AI assistance
│       └── rabbitmq-service/# Queue management
├── scripts/                 # Development scripts
│   ├── setup.sh            # Initial setup
│   ├── dev.sh              # Start development
│   ├── clean.sh            # Clean environment
│   └── logs.sh             # View logs
├── docker-compose.yml       # Service orchestration
├── .env.example            # Environment template
└── README.md               # This file
```

## 🔧 API Endpoints

### Gateway Service (Port 8080)
- `GET /health` - Health check
- `POST /users` - Create user
- `GET /users/:id` - Get user
- `POST /trips` - Create trip
- `GET /trips` - List trips
- `POST /bookings` - Create booking
- `POST /ai/chat` - AI chat

### Individual Services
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

## 🔐 Security

- JWT-based authentication
- CORS configuration
- Input validation and sanitization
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
- Review logs: `./scripts/logs.sh [service-name]`

**Database connection issues:**
- Verify MongoDB is running: `docker-compose ps mongodb`
- Check connection string in `.env`

**API keys not working:**
- Verify keys are correctly set in `.env`
- Restart services after updating environment variables

**Frontend build issues:**
- Use `--legacy-peer-deps` flag with npm
- Clear node_modules and reinstall
- Tailwind CSS has been temporarily removed due to configuration conflicts with Angular 19. The UI uses Bootstrap 5 and looks great. Tailwind can be re-added later if needed.

### Getting Help
- Check the logs: `./scripts/logs.sh`
- Open an issue on GitHub
- Review the troubleshooting section above

---

Built with ❤️ for solo travelers around the world 🌍