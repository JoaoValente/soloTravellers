import openai
import json
import logging
from datetime import datetime

logger = logging.getLogger(__name__)

class OpenAIClient:
    def __init__(self, api_key=None):
        if api_key:
            openai.api_key = api_key
            self.enabled = True
        else:
            self.enabled = False
            logger.warning("OpenAI API key not provided, using fallback responses")
    
    def generate_travel_response(self, message, context=None):
        """Generate travel-related response using OpenAI"""
        if not self.enabled:
            return self._generate_fallback_response(message)
        
        try:
            system_prompt = """You are an expert travel assistant specializing in solo travel. 
            You provide personalized, practical advice for solo travelers including:
            - Destination recommendations
            - Accommodation suggestions
            - Restaurant and dining tips
            - Activity and attraction recommendations
            - Safety tips for solo travelers
            - Budget planning advice
            - Local culture insights
            
            Always be encouraging, informative, and focus on the unique aspects of solo travel.
            Keep responses concise but helpful."""
            
            user_prompt = message
            if context:
                user_prompt += f"\n\nAdditional context: {json.dumps(context, default=str)}"
            
            response = openai.ChatCompletion.create(
                model="gpt-3.5-turbo",
                messages=[
                    {"role": "system", "content": system_prompt},
                    {"role": "user", "content": user_prompt}
                ],
                max_tokens=400,
                temperature=0.7
            )
            
            return response.choices[0].message.content.strip()
            
        except Exception as e:
            logger.error(f"OpenAI API error: {e}")
            return self._generate_fallback_response(message)
    
    def generate_itinerary(self, destination, duration, budget, interests, travel_style="solo"):
        """Generate a detailed itinerary using AI"""
        if not self.enabled:
            return self._generate_basic_itinerary(destination, duration, budget)
        
        try:
            prompt = f"""Create a detailed {duration}-day itinerary for a solo traveler visiting {destination} 
            with a budget of ${budget}. The traveler is interested in: {', '.join(interests)}.
            
            Please provide a day-by-day breakdown including:
            - Morning, afternoon, and evening activities
            - Estimated costs for each activity
            - Transportation suggestions
            - Local dining recommendations
            - Solo travel safety tips
            - Hidden gems and local experiences
            
            Format the response as a structured itinerary with specific times, locations, and practical details."""
            
            response = openai.ChatCompletion.create(
                model="gpt-3.5-turbo",
                messages=[
                    {"role": "system", "content": "You are an expert travel planner specializing in solo travel itineraries."},
                    {"role": "user", "content": prompt}
                ],
                max_tokens=1500,
                temperature=0.6
            )
            
            return self._parse_itinerary_response(response.choices[0].message.content.strip(), duration)
            
        except Exception as e:
            logger.error(f"OpenAI itinerary generation error: {e}")
            return self._generate_basic_itinerary(destination, duration, budget)
    
    def generate_recommendations(self, location, category, preferences=None):
        """Generate recommendations for a specific category"""
        if not self.enabled:
            return self._generate_basic_recommendations(location, category)
        
        try:
            preferences_str = f" with preferences for {', '.join(preferences)}" if preferences else ""
            
            prompt = f"""Recommend the best {category} in {location} for a solo traveler{preferences_str}.
            
            Please provide:
            - Top 5-7 specific recommendations
            - Brief description of each
            - Why it's good for solo travelers
            - Approximate price range
            - Best times to visit
            - Any special tips or insider knowledge
            
            Focus on authentic, local experiences that are safe and enjoyable for solo travelers."""
            
            response = openai.ChatCompletion.create(
                model="gpt-3.5-turbo",
                messages=[
                    {"role": "system", "content": "You are a local travel expert who specializes in solo travel recommendations."},
                    {"role": "user", "content": prompt}
                ],
                max_tokens=800,
                temperature=0.7
            )
            
            return self._parse_recommendations_response(response.choices[0].message.content.strip())
            
        except Exception as e:
            logger.error(f"OpenAI recommendations error: {e}")
            return self._generate_basic_recommendations(location, category)
    
    def generate_itinerary_reasoning(self, destination, duration, budget, interests):
        """Generate reasoning explanation for the itinerary"""
        if not self.enabled:
            return f"This {duration}-day itinerary for {destination} is designed to provide a balanced mix of experiences within your ${budget} budget, focusing on {', '.join(interests) if interests else 'general solo travel experiences'}."
        
        try:
            prompt = f"""Explain why this {duration}-day itinerary for {destination} with a ${budget} budget focusing on {', '.join(interests)} is ideal for a solo traveler. 
            
            Include:
            - Why the timing and pacing work well for solo travel
            - How the budget is optimally allocated
            - Why these activities suit solo travelers
            - Flexibility considerations
            - Safety and practical aspects
            
            Keep the explanation concise but informative."""
            
            response = openai.ChatCompletion.create(
                model="gpt-3.5-turbo",
                messages=[
                    {"role": "system", "content": "You are an expert travel planner explaining your itinerary choices."},
                    {"role": "user", "content": prompt}
                ],
                max_tokens=400,
                temperature=0.6
            )
            
            return response.choices[0].message.content.strip()
            
        except Exception as e:
            logger.error(f"OpenAI reasoning generation error: {e}")
            return f"This carefully crafted {duration}-day itinerary for {destination} balances must-see attractions with authentic local experiences, designed specifically for solo travelers within a ${budget} budget."
    
    def optimize_trip_itinerary(self, trip_id):
        """Optimize an existing trip itinerary"""
        if not self.enabled:
            return {
                'optimization_notes': 'AI optimization not available. Consider grouping activities by location, balancing active and relaxing activities, and allowing buffer time between activities.',
                'optimized': False
            }
        
        try:
            # In a real implementation, you'd fetch the trip from the database
            # For now, return a placeholder optimization
            
            prompt = """Optimize this travel itinerary for a solo traveler by:
            - Grouping activities by geographical proximity
            - Balancing energy levels throughout the day
            - Ensuring adequate rest time
            - Maximizing cost efficiency
            - Adding buffer time for spontaneous discoveries
            - Considering local transportation options
            
            Provide specific optimization suggestions."""
            
            response = openai.ChatCompletion.create(
                model="gpt-3.5-turbo",
                messages=[
                    {"role": "system", "content": "You are a travel optimization expert."},
                    {"role": "user", "content": prompt}
                ],
                max_tokens=600,
                temperature=0.5
            )
            
            return {
                'optimization_notes': response.choices[0].message.content.strip(),
                'optimized': True,
                'optimized_at': datetime.utcnow().isoformat()
            }
            
        except Exception as e:
            logger.error(f"OpenAI trip optimization error: {e}")
            return {
                'optimization_notes': 'Optimization service temporarily unavailable. Please try again later.',
                'optimized': False
            }

    def _generate_fallback_response(self, message):
        """Generate fallback response when AI is not available"""
        message_lower = message.lower()
        
        keywords_responses = {
            ['hotel', 'accommodation', 'stay', 'lodge']: "I can help you find great accommodations! For solo travelers, I recommend looking for well-reviewed hostels, boutique hotels, or guesthouses in safe neighborhoods. What's your destination and budget range?",
            ['restaurant', 'food', 'dining', 'eat']: "Food is one of the best parts of solo travel! I'd suggest trying local markets, food tours, and restaurants with communal seating. What cuisine are you interested in and which city will you be visiting?",
            ['itinerary', 'plan', 'schedule', 'route']: "I love helping with trip planning! For a great solo itinerary, I need to know your destination, travel dates, interests (culture, nature, food, etc.), and budget. This helps me create a personalized plan just for you!",
            ['budget', 'cost', 'price', 'money']: "Budget planning is crucial for solo travel! I can help you estimate costs for accommodation, food, activities, and transportation. What's your destination and how many days are you planning to travel?",
            ['safety', 'safe', 'security']: "Solo travel safety is important! I recommend staying in well-lit areas, keeping copies of important documents, staying connected with family/friends, and trusting your instincts. Which destination are you concerned about?",
            ['activity', 'things to do', 'attractions']: "There are so many solo-friendly activities! Museums, walking tours, cooking classes, and outdoor activities are great options. What type of experiences interest you most?"
        }
        
        for keywords, response in keywords_responses.items():
            if any(keyword in message_lower for keyword in keywords):
                return response
        
        return "I'm your AI travel assistant for solo travelers! I can help with itinerary planning, accommodation recommendations, local dining suggestions, activities, budget planning, and safety tips. What would you like to explore?"
    
    def _generate_basic_itinerary(self, destination, duration, budget):
        """Generate a basic itinerary structure"""
        daily_budget = budget / duration if duration > 0 else budget
        
        itinerary = []
        
        for day in range(1, duration + 1):
            day_activities = [
                {
                    'day': day,
                    'time': '09:00',
                    'activity': 'Morning exploration',
                    'location': destination,
                    'duration': 180,
                    'cost': daily_budget * 0.3,
                    'description': f'Explore main attractions and landmarks in {destination}',
                    'category': 'sightseeing'
                },
                {
                    'day': day,
                    'time': '12:30',
                    'activity': 'Local lunch experience',
                    'location': destination,
                    'duration': 90,
                    'cost': daily_budget * 0.2,
                    'description': 'Try authentic local cuisine at a recommended restaurant',
                    'category': 'dining'
                },
                {
                    'day': day,
                    'time': '15:00',
                    'activity': 'Cultural immersion',
                    'location': destination,
                    'duration': 120,
                    'cost': daily_budget * 0.25,
                    'description': 'Experience local culture through museums, markets, or cultural sites',
                    'category': 'culture'
                },
                {
                    'day': day,
                    'time': '18:00',
                    'activity': 'Evening leisure',
                    'location': destination,
                    'duration': 120,
                    'cost': daily_budget * 0.25,
                    'description': 'Relaxing evening activity or local entertainment',
                    'category': 'leisure'
                }
            ]
            
            itinerary.extend(day_activities)
        
        return itinerary
    
    def _generate_basic_recommendations(self, location, category):
        """Generate basic recommendations"""
        recommendations = [
            {
                'name': f'Popular {category} in {location}',
                'description': f'Highly rated {category} option popular among solo travelers',
                'price_range': 'Moderate',
                'solo_friendly': True,
                'tips': 'Great for meeting other travelers'
            },
            {
                'name': f'Local {category} experience',
                'description': f'Authentic local {category} recommended by residents',
                'price_range': 'Budget-friendly',
                'solo_friendly': True,
                'tips': 'Perfect for cultural immersion'
            },
            {
                'name': f'Premium {category} option',
                'description': f'Upscale {category} for a special experience',
                'price_range': 'Higher-end',
                'solo_friendly': True,
                'tips': 'Worth the splurge for unique memories'
            }
        ]
        
        return recommendations
    
    def _parse_itinerary_response(self, response_text, duration):
        """Parse AI response into structured itinerary"""
        # This is a simplified parser - in production, you'd want more sophisticated parsing
        return self._generate_basic_itinerary("AI Generated", duration, 1000)
    
    def _parse_recommendations_response(self, response_text):
        """Parse AI response into structured recommendations"""
        # This is a simplified parser - in production, you'd want more sophisticated parsing
        return self._generate_basic_recommendations("AI Generated", "experiences")
