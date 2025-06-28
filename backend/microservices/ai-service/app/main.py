import os
import json
import logging
from datetime import datetime
from flask import Flask, request, jsonify
from flask_cors import CORS
from dotenv import load_dotenv
import threading
import signal
import sys

# Import our modular components
from ollama_client import OllamaClient
from database import DatabaseClient
from rabbitmq_client import RabbitMQClient

# Load environment variables
load_dotenv()

app = Flask(__name__)
CORS(app)

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

class AIService:
    def __init__(self):
        # Initialize clients
        self.setup_clients()
        
    def setup_clients(self):
        """Initialize all service clients"""
        # Setup MongoDB client
        mongodb_uri = os.getenv('MONGODB_URI', 'mongodb://localhost:27017')
        self.db_client = DatabaseClient(mongodb_uri)
        
        # Setup RabbitMQ client
        rabbitmq_uri = os.getenv('RABBITMQ_URI', 'amqp://guest:guest@localhost:5672/')
        self.rabbitmq_client = RabbitMQClient(rabbitmq_uri)
        
        # Setup Ollama client
        ollama_url = os.getenv('OLLAMA_URL', 'http://localhost:11434')
        self.ollama_client = OllamaClient(ollama_url)
        
        logger.info("All AI service clients initialized successfully")

    def start_consuming(self):
        """Start consuming messages from RabbitMQ"""
        def callback(message):
            try:
                # Handle both direct message format and wrapped format from gateway
                if 'action' in message and 'data' in message:
                    # Direct format
                    action = message.get('action')
                    data = message.get('data')
                elif 'payload' in message and isinstance(message['payload'], dict):
                    # Wrapped format from gateway service
                    payload = message['payload']
                    action = payload.get('action')
                    data = payload.get('data')
                else:
                    logger.warning(f"Unknown message format: {message}")
                    return
                
                logger.info(f"Received AI message: {action}")
                
                if action == 'chat_message':
                    self.handle_chat_message(data)
                elif action == 'generate_itinerary':
                    self.handle_generate_itinerary(data)
                elif action == 'get_recommendations':
                    self.handle_get_recommendations(data)
                elif action == 'analyze_preferences':
                    self.handle_analyze_preferences(data)
                elif action == 'optimize_trip':
                    self.handle_optimize_trip(data)
                else:
                    logger.warning(f"Unknown action: {action}")
                    
            except Exception as e:
                logger.error(f"Error processing message: {e}")
        
        self.rabbitmq_client.start_consuming('ai_queue', callback)

    def handle_chat_message(self, data):
        """Handle chat message processing"""
        user_id = data.get('user_id')
        message = data.get('message')
        message_type = data.get('type', 'general')
        trip_id = data.get('trip_id')
        
        if not user_id or not message:
            logger.error("User ID and message are required")
            return
        
        # Generate AI response
        response = self.ollama_client.generate_travel_response(message, data.get('context'))
        
        # Save chat message to MongoDB
        self.db_client.save_chat_message(
            user_id=user_id,
            message=message,
            response=response,
            message_type=message_type,
            context=data.get('context', {}),
            trip_id=trip_id
        )

    def handle_generate_itinerary(self, data):
        """Handle itinerary generation"""
        user_id = data.get('user_id')
        destination = data.get('destination')
        duration = data.get('duration', 7)
        budget = data.get('budget', 1000)
        interests = data.get('interests', [])
        
        if not user_id or not destination:
            logger.error("User ID and destination are required")
            return
        
        # Generate itinerary using AI
        itinerary = self.ollama_client.generate_itinerary(destination, duration, budget, interests)
        reasoning = self.ollama_client.generate_itinerary_reasoning(destination, duration, budget, interests)
        
        # Save trip suggestion to MongoDB
        self.db_client.save_trip_suggestion(
            user_id=user_id,
            destination=destination,
            duration=duration,
            budget=budget,
            interests=interests,
            itinerary=itinerary,
            reasoning=reasoning
        )

    def handle_get_recommendations(self, data):
        """Handle recommendation requests"""
        location = data.get('location')
        category = data.get('category')
        budget = data.get('budget')
        user_id = data.get('user_id')
        
        logger.info(f"Getting recommendations for location: {location}, category: {category}, budget: {budget}")
        
        # Generate recommendations using AI
        recommendations = self.ollama_client.generate_recommendations(location, category, budget)
        
        # Save recommendations if user_id is provided
        if user_id:
            self.db_client.save_recommendations(user_id, location, category, recommendations)
        
        logger.info(f"Generated {len(recommendations)} recommendations")

    def handle_analyze_preferences(self, data):
        """Handle user preference analysis"""
        user_id = data.get('user_id')
        
        if not user_id:
            logger.error("User ID is required")
            return
        
        logger.info(f"Analyzing preferences for user: {user_id}")
        
        # Get user's chat history and trip history
        preferences = self.db_client.analyze_user_preferences(user_id)
        logger.info(f"Analyzed preferences for user {user_id}: {preferences}")

    def handle_optimize_trip(self, data):
        """Handle trip optimization"""
        trip_id = data.get('trip_id')
        user_id = data.get('user_id')
        
        if not trip_id:
            logger.error("Trip ID is required")
            return
        
        logger.info(f"Optimizing trip: {trip_id}")
        
        # Get trip details and optimize
        optimized_trip = self.ollama_client.optimize_trip_itinerary(trip_id)
        
        if optimized_trip and user_id:
            self.db_client.save_optimized_trip(user_id, trip_id, optimized_trip)

# Initialize AI service
ai_service = AIService()

@app.route('/health', methods=['GET'])
def health_check():
    """Health check endpoint"""
    return jsonify({
        'status': 'healthy',
        'service': 'ai-service',
        'timestamp': datetime.utcnow().isoformat()
    })

@app.route('/chat', methods=['POST'])
def chat():
    """Direct chat endpoint (for testing)"""
    data = request.get_json()
    
    if not data or 'message' not in data:
        return jsonify({'error': 'Message is required'}), 400
    
    response = ai_service.ollama_client.generate_travel_response(data['message'], data.get('context'))
    
    return jsonify({
        'response': response,
        'timestamp': datetime.utcnow().isoformat()
    })

def signal_handler(sig, frame):
    """Handle shutdown signals"""
    logger.info('Shutting down AI service...')
    try:
        if ai_service and hasattr(ai_service, 'rabbitmq_client'):
            ai_service.rabbitmq_client.close()
        if ai_service and hasattr(ai_service, 'db_client'):
            ai_service.db_client.close()
    except Exception as e:
        logger.error(f"Error during shutdown: {e}")
    sys.exit(0)

def start_message_consumer():
    """Start RabbitMQ message consumer in a separate thread"""
    try:
        ai_service.start_consuming()
    except Exception as e:
        logger.error(f"Error in message consumer: {e}")

if __name__ == '__main__':
    # Register signal handlers
    signal.signal(signal.SIGINT, signal_handler)
    signal.signal(signal.SIGTERM, signal_handler)
    
    # Start RabbitMQ consumer in a separate thread
    consumer_thread = threading.Thread(target=start_message_consumer, daemon=True)
    consumer_thread.start()
    
    # Start Flask app
    port = int(os.getenv('PORT', 8084))
    app.run(host='0.0.0.0', port=port, debug=False)
