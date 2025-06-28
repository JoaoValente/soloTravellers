#!/bin/bash

# Setup script for Ollama models in Solo Travellers
echo "🦙 Setting up Ollama models for Solo Travellers..."

# Check if Ollama container is running
if ! docker-compose ps ollama | grep -q "Up"; then
    echo "❌ Ollama service is not running. Please start with: docker-compose up -d ollama"
    exit 1
fi

echo "⏳ Waiting for Ollama service to be ready..."
sleep 10

# Download recommended models
echo "📥 Downloading Llama 3.1 8B (general purpose AI assistant)..."
docker-compose exec ollama ollama pull llama3.1:8b

echo "📥 Downloading CodeLlama 7B (code generation and analysis)..."
docker-compose exec ollama ollama pull codellama:7b

echo "📥 Downloading Mistral 7B (lightweight alternative)..."
docker-compose exec ollama ollama pull mistral:7b

# List installed models
echo "✅ Installed models:"
docker-compose exec ollama ollama list

echo ""
echo "🎉 Ollama setup complete!"
echo "🌐 Web UI available at: http://localhost:3000"
echo "🔌 API available at: http://localhost:11434"
echo ""
echo "💡 Test the API with:"
echo "curl -X POST http://localhost:11434/api/generate \\"
echo "  -H 'Content-Type: application/json' \\"
echo "  -d '{\"model\": \"llama3.1:8b\", \"prompt\": \"Hello!\", \"stream\": false}'"
