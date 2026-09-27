"""Prompt building and response validation for AI-generated trip plans.

Kept free of Flask/Ollama imports so it can be unit tested on its own.
The output shapes match the frontend's TripPlanResponse / Recommendation types.
"""
import json
import re
import uuid
from datetime import date, timedelta

MAX_DAYS = 14
MAX_ACTIVITIES_PER_DAY = 8
MAX_RECOMMENDATIONS = 10

RECOMMENDATION_TYPES = {'restaurant', 'attraction', 'activity', 'transport', 'accommodation'}


def clean_text(value, max_length=100):
    """Collapse whitespace so user input can't smuggle extra lines into a prompt."""
    return re.sub(r'\s+', ' ', str(value or '')).strip()[:max_length]


def clean_list(values, max_items=10, max_length=40):
    if not isinstance(values, list):
        return []
    cleaned = (clean_text(v, max_length) for v in values)
    return [v for v in cleaned if v][:max_items]


def to_number(value, default=0.0):
    try:
        number = float(value)
    except (TypeError, ValueError):
        return default
    return number if number >= 0 else default


_NUMBER_RE = re.compile(r'\d[\d,]*(?:\.\d+)?')


def to_cost(value, default=0.0):
    """Parse a model-reported cost, which small models often write as text
    ("€12", "20 EUR", "Free") rather than a clean number."""
    number = to_number(value, None)
    if number is not None:
        return number
    match = _NUMBER_RE.search(str(value or ''))
    if not match:
        return default
    try:
        return float(match.group().replace(',', ''))
    except ValueError:
        return default


def resolve_duration(duration, start_date, end_date):
    """Trip length in days: the explicit duration, else derived from the dates."""
    try:
        days = int(duration)
    except (TypeError, ValueError):
        days = 0
    if days <= 0 and start_date and end_date:
        try:
            days = (date.fromisoformat(end_date) - date.fromisoformat(start_date)).days + 1
        except ValueError:
            days = 0
    return max(1, min(days or 3, MAX_DAYS))


def build_itinerary_prompt(destination, days, budget, currency, interests, travel_style):
    interests_text = ', '.join(interests) if interests else 'general sightseeing'
    return f"""You are a travel planner for solo travellers. Plan a {days}-day trip to {destination}.
Total budget: {budget:.0f} {currency}. Travel style: {travel_style or 'balanced'}. Interests: {interests_text}.

Reply with JSON only, in exactly this shape:
{{
  "days": [
    {{
      "theme": "short title for the day",
      "activities": [
        {{
          "name": "place or activity",
          "description": "one sentence",
          "startTime": "09:00",
          "endTime": "11:00",
          "location": "neighbourhood or address",
          "category": "Sightseeing | Dining | Culture | Adventure | Relaxation | Transport",
          "cost": 0,
          "tips": ["one practical tip for a solo traveller"]
        }}
      ]
    }}
  ],
  "recommendations": [
    {{
      "type": "restaurant | attraction | activity | transport | accommodation",
      "name": "name",
      "description": "one sentence",
      "location": "area",
      "rating": 4.5,
      "priceRange": "$ | $$ | $$$"
    }}
  ]
}}

Rules: exactly {days} entries in "days", 3 to 5 activities each in chronological order, real places in {destination},
costs in {currency} as numbers, and daily costs that keep the whole trip within the budget. Give 4 to 6 recommendations."""


def build_recommendations_prompt(location, category, preferences):
    prefs = f" Preferences: {', '.join(preferences)}." if preferences else ''
    return f"""Recommend the best {category} in {location} for a solo traveller.{prefs}

Reply with JSON only, in exactly this shape:
{{"recommendations": [{{"type": "restaurant | attraction | activity | transport | accommodation",
"name": "name", "description": "one sentence on why it suits solo travellers", "location": "area",
"rating": 4.5, "priceRange": "$ | $$ | $$$"}}]}}

Give 5 to 7 real places."""


def parse_json(text):
    """Parse an LLM reply as a JSON object, tolerating stray text around it."""
    if not text:
        return None
    try:
        parsed = json.loads(text)
    except ValueError:
        start, end = text.find('{'), text.rfind('}')
        if start == -1 or end <= start:
            return None
        try:
            parsed = json.loads(text[start:end + 1])
        except ValueError:
            return None
    return parsed if isinstance(parsed, dict) else None


def normalize_recommendations(raw):
    """Keep only well-formed recommendations, coerced to the frontend's shape."""
    if not isinstance(raw, list):
        return []
    result = []
    for item in raw:
        if not isinstance(item, dict) or not clean_text(item.get('name')):
            continue
        rec_type = clean_text(item.get('type')).lower()
        result.append({
            'type': rec_type if rec_type in RECOMMENDATION_TYPES else 'attraction',
            'name': clean_text(item.get('name'), 120),
            'description': clean_text(item.get('description'), 300),
            'location': clean_text(item.get('location'), 120),
            'rating': min(to_number(item.get('rating')), 5.0),
            'priceRange': clean_text(item.get('priceRange'), 20),
            'imageUrl': '',
        })
    return result[:MAX_RECOMMENDATIONS]


def normalize_plan(raw, destination, days, budget, start_date=None):
    """Turn a raw LLM reply into a TripPlanResponse, or None if it is unusable."""
    if not isinstance(raw, dict) or not isinstance(raw.get('days'), list):
        return None

    try:
        first_day = date.fromisoformat(start_date) if start_date else None
    except ValueError:
        first_day = None

    itinerary = []
    for index, day in enumerate(raw['days'][:days], start=1):
        if not isinstance(day, dict) or not isinstance(day.get('activities'), list):
            continue

        activities = []
        for act in day['activities'][:MAX_ACTIVITIES_PER_DAY]:
            if not isinstance(act, dict) or not clean_text(act.get('name')):
                continue
            tips = clean_list(act.get('tips'), max_items=3, max_length=200)
            activity = {
                'id': uuid.uuid4().hex[:12],
                'name': clean_text(act.get('name'), 120),
                'description': clean_text(act.get('description'), 300),
                'startTime': clean_text(act.get('startTime'), 5),
                'endTime': clean_text(act.get('endTime'), 5),
                'location': clean_text(act.get('location'), 120) or destination,
                'category': clean_text(act.get('category'), 30) or 'Sightseeing',
                'cost': to_cost(act.get('cost')),
            }
            if tips:
                activity['tips'] = tips
            activities.append(activity)

        if not activities:
            continue
        itinerary.append({
            'day': index,
            'date': (first_day + timedelta(days=index - 1)).isoformat() if first_day else '',
            'theme': clean_text(day.get('theme'), 100) or f'Day {index}',
            'activities': activities,
            'estimatedCost': round(sum(a['cost'] for a in activities), 2),
        })

    if not itinerary:
        return None

    return {
        'id': f'plan-{uuid.uuid4().hex[:12]}',
        'destination': destination,
        'duration': len(itinerary),
        'totalBudget': budget,
        'itinerary': itinerary,
        'recommendations': normalize_recommendations(raw.get('recommendations')),
    }
