#!/bin/bash
# AI Service Validation Script

echo "🧪 Solo Travellers AI Service Validation"
echo "========================================"
echo

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker Desktop."
    exit 1
fi
echo "✅ Docker is running"

# Check if docker-compose.yml exists
if [ ! -f "docker-compose.yml" ]; then
    echo "❌ docker-compose.yml not found. Please run from project root."
    exit 1
fi
echo "✅ docker-compose.yml found"

# Check if services are running
echo
echo "🔍 Checking service status..."
docker-compose ps

# Test Ollama connection
echo
echo "🤖 Testing Ollama connection..."
if curl -s http://localhost:11434/api/tags > /dev/null; then
    echo "✅ Ollama is running"
    
    # Check available models
    models=$(curl -s http://localhost:11434/api/tags | python3 -c "
import sys, json
data = json.load(sys.stdin)
if 'models' in data and data['models']:
    for model in data['models']:
        print(f\"  - {model.get('name', 'Unknown')}\")
else:
    print('  No models found')
")
    echo "Available models:"
    echo "$models"
else
    echo "❌ Ollama is not responding"
    echo "   Try: docker-compose up -d ollama"
fi

# Test MongoDB
echo
echo "📊 Testing MongoDB connection..."
if curl -s http://localhost:27017 > /dev/null; then
    echo "✅ MongoDB is running"
else
    echo "❌ MongoDB is not responding"
    echo "   Try: docker-compose up -d mongodb"
fi

# Test RabbitMQ
echo
echo "🐰 Testing RabbitMQ connection..."
if curl -s http://localhost:15672 > /dev/null; then
    echo "✅ RabbitMQ is running"
    echo "   Management UI: http://localhost:15672 (guest/guest)"
else
    echo "❌ RabbitMQ is not responding"
    echo "   Try: docker-compose up -d rabbitmq"
fi

# Test AI Service
echo
echo "🧠 Testing AI Service..."
if curl -s http://localhost:8084/health > /dev/null; then
    echo "✅ AI Service is running"
    
    # Test chat endpoint
    echo "   Testing chat endpoint..."
    response=$(curl -s -X POST http://localhost:8084/chat \
        -H "Content-Type: application/json" \
        -d '{"message": "Hello, test message"}' \
        | python3 -c "
import sys, json
try:
    data = json.load(sys.stdin)
    print(data.get('response', 'No response'))[:100] + '...'
except:
    print('Invalid JSON response')
")
    echo "   Response: $response"
else
    echo "❌ AI Service is not responding"
    echo "   Try: docker-compose up -d ai-service"
fi

# Test Gateway Service
echo
echo "🚪 Testing Gateway Service..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Gateway Service is running"
else
    echo "❌ Gateway Service is not responding"
    echo "   Try: docker-compose up -d gateway-service"
fi

echo
echo "🎯 Quick Setup Commands:"
echo "   Start all services:     docker-compose up -d"
echo "   Download Ollama models: ./setup-ollama.sh"
echo "   View logs:              docker-compose logs -f ai-service"
echo "   Test AI service:        python backend/microservices/ai-service/test_ollama_service.py"
echo
echo "📚 Service URLs:"
echo "   Frontend:               http://localhost:4200"
echo "   API Gateway:            http://localhost:8080"
echo "   AI Service:             http://localhost:8084"
echo "   Ollama API:             http://localhost:11434"
echo "   Ollama Web UI:          http://localhost:3000"
echo "   MongoDB Express:        http://localhost:8086"
echo "   RabbitMQ Management:    http://localhost:15672"
echo
