import pymongo
from bson import ObjectId
from datetime import datetime
import logging

logger = logging.getLogger(__name__)

class DatabaseClient:
    def __init__(self, mongodb_uri, database_name='solo_travellers'):
        self.client = pymongo.MongoClient(mongodb_uri)
        self.db = self.client[database_name]
        self.chat_messages = self.db.chat_messages
        self.trip_suggestions = self.db.trip_suggestions
        self.user_preferences = self.db.user_preferences
        
        logger.info(f"Connected to MongoDB database: {database_name}")
    
    def save_chat_message(self, user_id, message, response, message_type='general', context=None, trip_id=None):
        """Save a chat message to the database"""
        try:
            chat_doc = {
                'user_id': ObjectId(user_id),
                'message': message,
                'response': response,
                'type': message_type,
                'context': context or {},
                'created_at': datetime.utcnow()
            }
            
            if trip_id:
                chat_doc['trip_id'] = ObjectId(trip_id)
            
            result = self.chat_messages.insert_one(chat_doc)
            logger.info(f"Chat message saved with ID: {result.inserted_id}")
            return str(result.inserted_id)
            
        except Exception as e:
            logger.error(f"Failed to save chat message: {e}")
            return None
    
    def save_trip_suggestion(self, user_id, destination, duration, budget, interests, itinerary, reasoning):
        """Save a generated trip suggestion"""
        try:
            suggestion_doc = {
                'user_id': ObjectId(user_id),
                'destination': destination,
                'duration': duration,
                'budget': budget,
                'interests': interests,
                'itinerary': itinerary,
                'reasoning': reasoning,
                'created_at': datetime.utcnow()
            }
            
            result = self.trip_suggestions.insert_one(suggestion_doc)
            logger.info(f"Trip suggestion saved with ID: {result.inserted_id}")
            return str(result.inserted_id)
            
        except Exception as e:
            logger.error(f"Failed to save trip suggestion: {e}")
            return None
    
    def get_user_chat_history(self, user_id, limit=50):
        """Get recent chat history for a user"""
        try:
            cursor = self.chat_messages.find(
                {'user_id': ObjectId(user_id)}
            ).sort('created_at', -1).limit(limit)
            
            messages = []
            for doc in cursor:
                doc['_id'] = str(doc['_id'])
                doc['user_id'] = str(doc['user_id'])
                if 'trip_id' in doc:
                    doc['trip_id'] = str(doc['trip_id'])
                messages.append(doc)
            
            return messages
            
        except Exception as e:
            logger.error(f"Failed to get chat history: {e}")
            return []
    
    def get_trip_suggestions(self, user_id, limit=20):
        """Get recent trip suggestions for a user"""
        try:
            cursor = self.trip_suggestions.find(
                {'user_id': ObjectId(user_id)}
            ).sort('created_at', -1).limit(limit)
            
            suggestions = []
            for doc in cursor:
                doc['_id'] = str(doc['_id'])
                doc['user_id'] = str(doc['user_id'])
                suggestions.append(doc)
            
            return suggestions
            
        except Exception as e:
            logger.error(f"Failed to get trip suggestions: {e}")
            return []
    
    def save_user_preferences(self, user_id, preferences):
        """Save or update user preferences"""
        try:
            preferences_doc = {
                'user_id': ObjectId(user_id),
                'preferences': preferences,
                'updated_at': datetime.utcnow()
            }
            
            # Upsert - update if exists, insert if not
            result = self.user_preferences.update_one(
                {'user_id': ObjectId(user_id)},
                {'$set': preferences_doc},
                upsert=True
            )
            
            logger.info(f"User preferences saved for user: {user_id}")
            return True
            
        except Exception as e:
            logger.error(f"Failed to save user preferences: {e}")
            return False
    
    def get_user_preferences(self, user_id):
        """Get user preferences"""
        try:
            doc = self.user_preferences.find_one({'user_id': ObjectId(user_id)})
            
            if doc:
                doc['_id'] = str(doc['_id'])
                doc['user_id'] = str(doc['user_id'])
                return doc
            
            return None
            
        except Exception as e:
            logger.error(f"Failed to get user preferences: {e}")
            return None
    
    def save_recommendations(self, user_id, location, category, recommendations):
        """Save recommendations for a user"""
        try:
            rec_doc = {
                'user_id': ObjectId(user_id),
                'location': location,
                'category': category,
                'recommendations': recommendations,
                'created_at': datetime.utcnow()
            }
            
            result = self.db.recommendations.insert_one(rec_doc)
            logger.info(f"Recommendations saved with ID: {result.inserted_id}")
            return str(result.inserted_id)
            
        except Exception as e:
            logger.error(f"Failed to save recommendations: {e}")
            return None
    
    def analyze_user_preferences(self, user_id):
        """Analyze user preferences based on chat history and trip suggestions"""
        try:
            # Get user's chat history
            chat_history = self.get_user_chat_history(user_id, limit=100)
            trip_suggestions = self.get_trip_suggestions(user_id, limit=20)
            
            # Simple preference analysis based on keywords
            preferences = {
                'destinations': [],
                'interests': [],
                'budget_range': 'medium',
                'travel_style': 'balanced',
                'analyzed_at': datetime.utcnow()
            }
            
            # Analyze destination preferences
            destinations = set()
            for trip in trip_suggestions:
                destinations.add(trip.get('destination', ''))
            preferences['destinations'] = list(destinations)
            
            # Analyze interest keywords from chat messages
            interests = set()
            interest_keywords = ['culture', 'food', 'adventure', 'history', 'nature', 'art', 'music', 'shopping']
            
            for msg in chat_history:
                message_text = msg.get('message', '').lower()
                for keyword in interest_keywords:
                    if keyword in message_text:
                        interests.add(keyword)
            
            preferences['interests'] = list(interests)
            
            return preferences
            
        except Exception as e:
            logger.error(f"Failed to analyze user preferences: {e}")
            return {}
    
    def save_optimized_trip(self, user_id, trip_id, optimized_trip):
        """Save an optimized trip"""
        try:
            optimized_doc = {
                'user_id': ObjectId(user_id),
                'original_trip_id': ObjectId(trip_id),
                'optimized_itinerary': optimized_trip,
                'created_at': datetime.utcnow()
            }
            
            result = self.db.optimized_trips.insert_one(optimized_doc)
            logger.info(f"Optimized trip saved with ID: {result.inserted_id}")
            return str(result.inserted_id)
            
        except Exception as e:
            logger.error(f"Failed to save optimized trip: {e}")
            return None

    def close(self):
        """Close database connection"""
        if self.client:
            self.client.close()
            logger.info("Database connection closed")
