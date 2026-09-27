import requests
import json
import logging
import os
import threading
import time
from datetime import datetime

import itinerary as itinerary_utils

logger = logging.getLogger(__name__)

class OllamaClient:
    def __init__(self, ollama_url=None):
        self.ollama_url = ollama_url or "http://localhost:11434"
        self.api_url = f"{self.ollama_url}/api"
        # llama3.2:3b fits in a default Docker Desktop VM; llama3.1:8b plans better but
        # needs ~6 GB free for the model alone.
        self.default_model = os.getenv("OLLAMA_MODEL", "llama3.2:3b")
        # Per request thread: did the last completion fail at the Ollama level
        # (model missing, out of memory, timeout) rather than return text?
        self._call_state = threading.local()
        self._available = False
        self._last_check = None  # monotonic time of the last check

        if self.enabled:
            logger.info(f"Connected to Ollama at {self.ollama_url}")
        else:
            logger.warning("Ollama not available yet, will keep retrying")

    @property
    def enabled(self):
        """Whether Ollama is reachable. Re-checked lazily so the service recovers
        when Ollama starts after it does (as it does under docker compose)."""
        if not self._available and (self._last_check is None or time.monotonic() - self._last_check > 5):
            self._available = self._check_connection()
            self._last_check = time.monotonic()
        return self._available

    def _check_connection(self):
        """Check if Ollama is available"""
        try:
            response = requests.get(f"{self.api_url}/tags", timeout=5)
            return response.status_code == 200
        except Exception as e:
            logger.warning(f"Ollama connection failed: {e}")
            return False
    
    @property
    def last_call_failed(self):
        """True when this thread's last completion got no answer from the model."""
        return getattr(self._call_state, 'failed', False)

    def _generate_completion(self, prompt, model=None, max_tokens=400, temperature=0.7,
                             json_mode=False, timeout=60):
        """Generate completion using Ollama"""
        self._call_state.failed = True
        if not self.enabled:
            return None
            
        try:
            model = model or self.default_model
            
            payload = {
                "model": model,
                "prompt": prompt,
                "stream": False,
                "options": {
                    "temperature": temperature,
                    "num_predict": max_tokens
                }
            }
            if json_mode:
                payload["format"] = "json"
            
            response = requests.post(
                f"{self.api_url}/generate",
                json=payload,
                timeout=timeout
            )
            
            if response.status_code == 200:
                result = response.json()
                self._call_state.failed = False
                return result.get('response', '').strip()
            else:
                logger.error(f"Ollama API error: {response.status_code} - {response.text}")
                return None
                
        except Exception as e:
            logger.error(f"Ollama generation error: {e}")
            return None
    
    def generate_travel_response(self, message, context=None):
        """Generate travel-related response using Ollama"""
        if not self.enabled:
            return self._generate_fallback_response(message)
        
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
Keep responses concise but helpful (under 300 words)."""
        
        user_prompt = message
        if context:
            user_prompt += f"\n\nAdditional context: {json.dumps(context, default=str)}"
        
        full_prompt = f"{system_prompt}\n\nUser: {user_prompt}\nAssistant:"
        
        # On CPU, 400 tokens can take a few minutes; the default 60s timeout would
        # make every chat reply fall back to a canned answer.
        response = self._generate_completion(full_prompt, max_tokens=400, temperature=0.7, timeout=280)

        if response:
            return response
        else:
            return self._generate_fallback_response(message)
    
    
    def generate_itinerary(self, destination, duration, budget, interests, travel_style="solo"):
        """Generate a detailed itinerary using Ollama"""
        if not self.enabled:
            return self._generate_basic_itinerary(destination, duration, budget)
        
        prompt = f"""Create a detailed {duration}-day itinerary for a solo traveler visiting {destination} 
with a budget of ${budget}. The traveler is interested in: {', '.join(interests)}.

Please provide a day-by-day breakdown including:
- Morning, afternoon, and evening activities
- Estimated costs for each activity
- Transportation suggestions
- Local dining recommendations
- Solo travel safety tips
- Hidden gems and local experiences

Format the response as a structured itinerary with specific times, locations, and practical details.
Keep the response comprehensive but concise."""
        
        response = self._generate_completion(prompt, max_tokens=1500, temperature=0.6)
        
        if response:
            return self._parse_itinerary_response(response, duration)
        else:
            return self._generate_basic_itinerary(destination, duration, budget)
    
    def generate_recommendations(self, location, category, preferences=None):
        """Generate recommendations for a specific category using Ollama"""
        if not self.enabled:
            return self._generate_basic_recommendations(location, category)
        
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
        
        response = self._generate_completion(prompt, max_tokens=800, temperature=0.7)
        
        if response:
            return self._parse_recommendations_response(response)
        else:
            return self._generate_basic_recommendations(location, category)
    
    def generate_itinerary_reasoning(self, destination, duration, budget, interests):
        """Generate reasoning explanation for the itinerary using Ollama"""
        if not self.enabled:
            return f"This {duration}-day itinerary for {destination} is designed to provide a balanced mix of experiences within your ${budget} budget, focusing on {', '.join(interests) if interests else 'general solo travel experiences'}."
        
        prompt = f"""Explain why this {duration}-day itinerary for {destination} with a ${budget} budget focusing on {', '.join(interests)} is ideal for a solo traveler. 

Include:
- Why the timing and pacing work well for solo travel
- How the budget is optimally allocated
- Why these activities suit solo travelers
- Flexibility considerations
- Safety and practical aspects

Keep the explanation concise but informative (under 250 words)."""
        
        response = self._generate_completion(prompt, max_tokens=400, temperature=0.6)
        
        if response:
            return response
        else:
            return f"This carefully crafted {duration}-day itinerary for {destination} balances must-see attractions with authentic local experiences, designed specifically for solo travelers within a ${budget} budget."
    
    def optimize_trip_itinerary(self, trip_id):
        """Optimize an existing trip itinerary using Ollama"""
        if not self.enabled:
            return {
                'optimization_notes': 'AI optimization not available. Consider grouping activities by location, balancing active and relaxing activities, and allowing buffer time between activities.',
                'optimized': False
            }
        
        prompt = """Optimize this travel itinerary for a solo traveler by:
- Grouping activities by geographical proximity
- Balancing energy levels throughout the day
- Ensuring adequate rest time
- Maximizing cost efficiency
- Adding buffer time for spontaneous discoveries
- Considering local transportation options

Provide specific optimization suggestions in a clear, actionable format."""
        
        response = self._generate_completion(prompt, max_tokens=600, temperature=0.5)
        
        if response:
            return {
                'optimization_notes': response,
                'optimized': True,
                'optimized_at': datetime.utcnow().isoformat()
            }
        else:
            return {
                'optimization_notes': 'Optimization service temporarily unavailable. Please try again later.',
                'optimized': False
            }

    def plan_itinerary(self, destination, days, budget, currency, interests, travel_style, start_date=None):
        """Generate a validated trip plan, or None if Ollama gave no usable answer.

        Retries once, but only when Ollama actually answered with something
        unparseable (small models occasionally return malformed JSON) — not
        when the call timed out, since on CPU a single generation can already
        take several minutes and retrying would just double an already-long wait
        for the same result."""
        prompt = itinerary_utils.build_itinerary_prompt(destination, days, budget, currency, interests, travel_style)
        for attempt in range(2):
            reply = self._generate_completion(prompt, max_tokens=3500, temperature=0.6,
                                              json_mode=True, timeout=580)
            plan = itinerary_utils.normalize_plan(itinerary_utils.parse_json(reply), destination, days, budget, start_date)
            if plan:
                plan['currency'] = currency
                return plan
            logger.warning(f"Unusable itinerary from Ollama (attempt {attempt + 1})")
            if self.last_call_failed:
                break
        return None

    def recommend(self, location, category, preferences=None):
        """Return validated recommendations, or None if Ollama gave no usable answer."""
        prompt = itinerary_utils.build_recommendations_prompt(location, category, preferences or [])
        reply = self._generate_completion(prompt, max_tokens=1200, temperature=0.7,
                                          json_mode=True, timeout=580)
        parsed = itinerary_utils.parse_json(reply)
        recommendations = itinerary_utils.normalize_recommendations(parsed.get('recommendations') if parsed else None)
        return recommendations or None

    def _generate_fallback_response(self, message):
        """Generate fallback response when AI is not available"""
        message_lower = message.lower()
        
        keywords_responses = {
            ('hotel', 'accommodation', 'stay', 'lodge'): "I can help you find great accommodations! For solo travelers, I recommend looking for well-reviewed hostels, boutique hotels, or guesthouses in safe neighborhoods. What's your destination and budget range?",
            ('restaurant', 'food', 'dining', 'eat'): "Food is one of the best parts of solo travel! I'd suggest trying local markets, food tours, and restaurants with communal seating. What cuisine are you interested in and which city will you be visiting?",
            ('itinerary', 'plan', 'schedule', 'route'): "I love helping with trip planning! For a great solo itinerary, I need to know your destination, travel dates, interests (culture, nature, food, etc.), and budget. This helps me create a personalized plan just for you!",
            ('budget', 'cost', 'price', 'money'): "Budget planning is crucial for solo travel! I can help you estimate costs for accommodation, food, activities, and transportation. What's your destination and how many days are you planning to travel?",
            ('safety', 'safe', 'security'): "Solo travel safety is important! I recommend staying in well-lit areas, keeping copies of important documents, staying connected with family/friends, and trusting your instincts. Which destination are you concerned about?",
            ('activity', 'things to do', 'attractions'): "There are so many solo-friendly activities! Museums, walking tours, cooking classes, and outdoor activities are great options. What type of experiences interest you most?"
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
