#!/usr/bin/env python3
"""
Test script for AI Service with Ollama integration
"""

import requests
import json
import sys
import os

# Add the app directory to the Python path
sys.path.append(os.path.join(os.path.dirname(__file__), 'app'))

from ollama_client import OllamaClient

def test_ollama_connection():
    """Test direct connection to Ollama"""
    print("Testing Ollama connection...")
    
    ollama_url = os.getenv('OLLAMA_URL', 'http://localhost:11434')
    client = OllamaClient(ollama_url)
    
    if client.enabled:
        print("✅ Ollama connection successful")
        
        # Test text generation
        response = client.generate_travel_response(
            "I'm planning a solo trip to Paris. What are some must-see attractions?"
        )
        
        if response:
            print("✅ Text generation successful")
            print(f"Response: {response[:100]}...")
        else:
            print("❌ Text generation failed")
            return False
    else:
        print("❌ Ollama connection failed")
        return False
    
    return True

def test_ai_service_health():
    """Test AI service health endpoint"""
    print("\nTesting AI service health...")
    
    try:
        response = requests.get('http://localhost:8084/health', timeout=5)
        if response.status_code == 200:
            print("✅ AI service health check passed")
            print(f"Response: {response.json()}")
            return True
        else:
            print(f"❌ AI service health check failed: {response.status_code}")
            return False
    except Exception as e:
        print(f"❌ AI service health check failed: {e}")
        return False

def test_ai_service_chat():
    """Test AI service chat endpoint"""
    print("\nTesting AI service chat endpoint...")
    
    try:
        payload = {
            "message": "What are the best solo travel destinations in Europe?",
            "context": {"user_preferences": ["culture", "food", "history"]}
        }
        
        response = requests.post(
            'http://localhost:8084/chat',
            json=payload,
            timeout=60
        )
        
        if response.status_code == 200:
            result = response.json()
            print("✅ AI service chat test passed")
            print(f"Response: {result.get('response', '')[:100]}...")
            return True
        else:
            print(f"❌ AI service chat test failed: {response.status_code}")
            print(f"Error: {response.text}")
            return False
    except Exception as e:
        print(f"❌ AI service chat test failed: {e}")
        return False

def test_ollama_models():
    """Test available Ollama models"""
    print("\nTesting available Ollama models...")
    
    try:
        ollama_url = os.getenv('OLLAMA_URL', 'http://localhost:11434')
        response = requests.get(f'{ollama_url}/api/tags', timeout=10)
        
        if response.status_code == 200:
            models = response.json()
            print("✅ Ollama models retrieved successfully")
            
            if 'models' in models and models['models']:
                print("Available models:")
                for model in models['models']:
                    print(f"  - {model.get('name', 'Unknown')}")
                return True
            else:
                print("⚠️  No models found. Please run: docker-compose exec ollama ollama pull llama3.1:8b")
                return False
        else:
            print(f"❌ Failed to get Ollama models: {response.status_code}")
            return False
    except Exception as e:
        print(f"❌ Failed to get Ollama models: {e}")
        return False

def test_imports():
    """Test that all modules can be imported correctly"""
    print("Testing module imports...")
    
    try:
        from ollama_client import OllamaClient
        print("✅ Ollama client imported successfully")
        
        from database import DatabaseClient
        print("✅ Database client imported successfully")
        
        from rabbitmq_client import RabbitMQClient
        print("✅ RabbitMQ client imported successfully")
        
        # Test basic class structure
        ollama_client = OllamaClient("http://localhost:11434")
        print("✅ Ollama client can be instantiated")
        
        # Test fallback responses
        response = ollama_client._generate_fallback_response("Hello, I need help with hotels")
        print(f"✅ Fallback response works: {response[:50]}...")
        
        return True
        
    except Exception as e:
        print(f"❌ Import error: {e}")
        return False

def main():
    """Run all tests"""
    print("AI Service with Ollama Integration Test Suite")
    print("=" * 50)
    
    tests = [
        test_imports,
        test_ollama_connection,
        test_ollama_models,
        test_ai_service_health,
        test_ai_service_chat
    ]
    
    passed = 0
    total = len(tests)
    
    for test in tests:
        try:
            if test():
                passed += 1
            print()
        except Exception as e:
            print(f"❌ Test {test.__name__} crashed: {e}")
            print()
    
    print("=" * 50)
    print(f"Test Results: {passed}/{total} tests passed")
    
    if passed == total:
        print("🎉 All tests passed!")
        return 0
    else:
        print("⚠️  Some tests failed. Check the output above.")
        return 1

if __name__ == '__main__':
    sys.exit(main())
