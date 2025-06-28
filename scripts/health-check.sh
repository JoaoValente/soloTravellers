#!/bin/bash

echo "🔍 Checking Solo Travellers services health..."
echo "=============================================="

# Function to check service health
check_service() {
    local name=$1
    local url=$2
    local expected_code=${3:-200}
    
    echo -n "Checking $name... "
    
    if curl -s -o /dev/null -w "%{http_code}" "$url" | grep -q "$expected_code"; then
        echo "✅ Healthy"
        return 0
    else
        echo "❌ Unhealthy"
        return 1
    fi
}

# Function to check if port is open
check_port() {
    local name=$1
    local port=$2
    
    echo -n "Checking $name (port $port)... "
    
    if nc -z localhost $port 2>/dev/null; then
        echo "✅ Listening"
        return 0
    else
        echo "❌ Not responding"
        return 1
    fi
}

echo "📡 Core Application Services:"
check_service "Frontend" "http://localhost:4200" "200"
check_service "Gateway Service" "http://localhost:8080/health" "200"
check_service "User Service" "http://localhost:8081/health" "200"
check_service "Trip Service" "http://localhost:8082/health" "200"
check_service "Booking Service" "http://localhost:8083/health" "200"
check_service "AI Service" "http://localhost:8084/health" "200"

echo ""
echo "🗄️ Infrastructure Services:"
check_port "MongoDB" "27017"
check_port "RabbitMQ" "5672"
check_service "RabbitMQ Management" "http://localhost:15672" "200"
check_service "MongoDB Express" "http://localhost:8086" "200"

echo ""
echo "🌐 Self-Hosted API Services:"
check_service "OpenTripMap" "http://localhost:5000/0.1/places/geoname?name=Paris" "200"
check_service "Overpass API" "http://localhost:12345/api/status" "200"
check_service "OpenRouteService" "http://localhost:8080/ors/v2/health" "200"
check_service "Ollama" "http://localhost:11434/api/tags" "200"
check_service "Ollama Web UI" "http://localhost:3000" "200"

echo ""
echo "🧠 LLM Models Status:"
echo "Available models:"
curl -s http://localhost:11434/api/tags | jq '.models[].name' 2>/dev/null || echo "❌ Could not fetch models"

echo ""
echo "📊 Quick Stats:"
echo "Docker containers running:"
docker ps --format "table {{.Names}}\t{{.Status}}" | grep solo-travellers || echo "No containers found"

echo ""
echo "💾 Storage Usage:"
docker system df

echo ""
echo "=============================================="
echo "Health check complete! 🎉"
echo ""
echo "🌐 Access URLs:"
echo "  Frontend:           http://localhost:4200"
echo "  API Gateway:        http://localhost:8080"
echo "  MongoDB Express:    http://localhost:8086"
echo "  RabbitMQ Management: http://localhost:15672"
echo "  Ollama Web UI:      http://localhost:3000"
echo ""
echo "📚 For more info, see: SELF_HOSTED_APIS.md"
