#!/usr/bin/env python3
"""
Test script to verify the Flask AI service structure
"""
import sys
import os

# Add the app directory to the Python path
sys.path.insert(0, os.path.join(os.path.dirname(__file__), 'app'))

def test_imports():
    """Test that all modules can be imported correctly"""
    try:
        print("Testing OpenAI client import...")
        from openai_client import OpenAIClient
        print("✓ OpenAI client imported successfully")
        
        print("Testing Database client import...")
        from database import DatabaseClient
        print("✓ Database client imported successfully")
        
        print("Testing RabbitMQ client import...")
        from rabbitmq_client import RabbitMQClient
        print("✓ RabbitMQ client imported successfully")
        
        print("Testing main app structure...")
        # Test basic class structure without initializing
        openai_client = OpenAIClient()  # Should work without API key
        print("✓ OpenAI client can be instantiated")
        
        # Test fallback responses
        response = openai_client._generate_fallback_response("Hello, I need help with hotels")
        print(f"✓ Fallback response works: {response[:50]}...")
        
        print("\nAll imports and basic functionality work correctly!")
        return True
        
    except Exception as e:
        print(f"✗ Error: {e}")
        return False

def test_basic_functionality():
    """Test basic functionality without external dependencies"""
    try:
        from openai_client import OpenAIClient
        
        # Test OpenAI client without API key (should use fallbacks)
        client = OpenAIClient()
        
        # Test basic itinerary generation
        itinerary = client._generate_basic_itinerary("Paris", 3, 1500)
        print(f"✓ Basic itinerary generated with {len(itinerary)} activities")
        
        # Test basic recommendations
        recommendations = client._generate_basic_recommendations("Tokyo", "restaurants")
        print(f"✓ Basic recommendations generated: {len(recommendations)} items")
        
        print("\nBasic functionality tests passed!")
        return True
        
    except Exception as e:
        print(f"✗ Functionality test error: {e}")
        return False

if __name__ == "__main__":
    print("Flask AI Service Structure Test")
    print("=" * 40)
    
    success = True
    success &= test_imports()
    success &= test_basic_functionality()
    
    if success:
        print("\n🎉 All tests passed! The Flask AI service is properly structured.")
        sys.exit(0)
    else:
        print("\n❌ Some tests failed. Please check the errors above.")
        sys.exit(1)
