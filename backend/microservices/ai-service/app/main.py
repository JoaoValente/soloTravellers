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
import itinerary as itinerary_utils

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
        
        # Setup RabbitMQ client. The HTTP API does not need it, so a broker outage
        # must not stop the service from starting.
        rabbitmq_uri = os.getenv('RABBITMQ_URI', 'amqp://guest:guest@localhost:5672/')
        try:
            self.rabbitmq_client = RabbitMQClient(rabbitmq_uri)
        except Exception as e:
            logger.warning(f"RabbitMQ unavailable, queue consumer disabled: {e}")
            self.rabbitmq_client = None
        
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
        
        if self.rabbitmq_client is None:
            logger.warning("No RabbitMQ connection, not consuming ai_queue")
            return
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

def current_user_id():
    """The authenticated user's ID, set by the gateway after it validates the JWT."""
    return request.headers.get('X-User-ID')


def save_quietly(save, *args, **kwargs):
    """Persisting history must never fail the request the user is waiting on."""
    try:
        save(*args, **kwargs)
    except Exception as e:
        logger.error(f"Failed to persist AI result: {e}")


def model_unavailable():
    return jsonify({'error': 'The AI model is not available right now, please try again shortly'}), 503


@app.route('/chat', methods=['POST'])
def chat():
    """Travel assistant chat."""
    data = request.get_json(silent=True)

    if not data or not str(data.get('message', '')).strip():
        return jsonify({'error': 'Message is required'}), 400

    message = str(data['message']).strip()[:2000]
    model_available = ai_service.ollama_client.enabled
    response = ai_service.ollama_client.generate_travel_response(message, data.get('context'))
    # A reachable Ollama can still fail to answer (model not pulled, not enough memory).
    model_available = model_available and not getattr(ai_service.ollama_client, 'last_call_failed', False)

    user_id = current_user_id()
    if user_id and model_available:
        save_quietly(ai_service.db_client.save_chat_message,
                     user_id=user_id, message=message, response=response,
                     message_type=data.get('type', 'general'),
                     context=data.get('context', {}), trip_id=data.get('trip_id') or None)

    return jsonify({
        'response': response,
        # Canned answers are used when Ollama is unreachable; let clients tell.
        'source': 'model' if model_available else 'fallback',
        'timestamp': datetime.utcnow().isoformat()
    })


@app.route('/generate-itinerary', methods=['POST'])
def generate_itinerary():
    """Generate a day-by-day itinerary. Body and response follow the frontend's
    TripPlanRequest / TripPlanResponse types."""
    data = request.get_json(silent=True) or {}

    destination = itinerary_utils.clean_text(data.get('destination'))
    if not destination:
        return jsonify({'error': 'Destination is required'}), 400

    days = itinerary_utils.resolve_duration(data.get('duration'), data.get('startDate'), data.get('endDate'))
    budget = itinerary_utils.to_number(data.get('budgetAmount'), itinerary_utils.to_number(data.get('budget'), 1000.0)) or 1000.0
    currency = itinerary_utils.clean_text(data.get('budgetCurrency'), 3).upper() or 'USD'
    interests = itinerary_utils.clean_list(data.get('interests'))
    travel_style = itinerary_utils.clean_text(data.get('travelStyle'), 30)

    if not ai_service.ollama_client.enabled:
        return model_unavailable()

    plan = ai_service.ollama_client.plan_itinerary(destination, days, budget, currency, interests,
                                                   travel_style, data.get('startDate'))
    if plan is None:
        if getattr(ai_service.ollama_client, 'last_call_failed', False):
            return model_unavailable()
        return jsonify({'error': 'The AI model returned an unusable plan, please try again'}), 502

    user_id = current_user_id()
    if user_id:
        save_quietly(ai_service.db_client.save_trip_suggestion,
                     user_id=user_id, destination=destination, duration=plan['duration'], budget=budget,
                     interests=interests, itinerary=plan['itinerary'], reasoning='')

    return jsonify(plan)


@app.route('/get-recommendations', methods=['POST'])
def get_recommendations():
    """Recommend places for a location and category."""
    data = request.get_json(silent=True) or {}

    location = itinerary_utils.clean_text(data.get('location') or data.get('destination'))
    if not location:
        return jsonify({'error': 'Location is required'}), 400
    category = itinerary_utils.clean_text(data.get('category'), 40) or 'things to do'
    preferences = itinerary_utils.clean_list(data.get('interests') or data.get('preferences'))

    if not ai_service.ollama_client.enabled:
        return model_unavailable()

    recommendations = ai_service.ollama_client.recommend(location, category, preferences)
    if recommendations is None:
        if getattr(ai_service.ollama_client, 'last_call_failed', False):
            return model_unavailable()
        return jsonify({'error': 'The AI model returned no usable recommendations, please try again'}), 502

    user_id = current_user_id()
    if user_id:
        save_quietly(ai_service.db_client.save_recommendations, user_id, location, category, recommendations)

    return jsonify({'recommendations': recommendations})


def signal_handler(sig, frame):
    """Handle shutdown signals"""
    logger.info('Shutting down AI service...')
    try:
        if ai_service and getattr(ai_service, 'rabbitmq_client', None):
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
