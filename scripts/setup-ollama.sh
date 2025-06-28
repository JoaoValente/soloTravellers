#!/bin/bash

# Setup script for Ollama with GPT-4 class models
echo "Setting up Ollama with LLM models..."

# Wait for Ollama to be ready
echo "Waiting for Ollama to start..."
until curl -f http://localhost:11434/api/tags; do
    echo "Waiting for Ollama..."
    sleep 5
done

echo "Ollama is ready. Installing models..."

# Install Llama 3.1 8B (GPT-4 class performance)
echo "Installing Llama 3.1 8B model..."
docker exec -it solo-travellers-ollama-1 ollama pull llama3.1:8b

# Install Mistral 7B (Good for reasoning)
echo "Installing Mistral 7B model..."
docker exec -it solo-travellers-ollama-1 ollama pull mistral:7b

# Install CodeLlama for code generation
echo "Installing CodeLlama model..."
docker exec -it solo-travellers-ollama-1 ollama pull codellama:7b

echo "Model installation complete!"
echo "You can access the Ollama Web UI at http://localhost:3000"
echo "Ollama API is available at http://localhost:11434"
