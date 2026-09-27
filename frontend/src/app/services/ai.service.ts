import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../environments/environment';

export interface TripPlanRequest {
  destination: string;
  duration: number;
  budget: string | number;  // Allow both string preset and custom number
  budgetAmount?: number;    // For custom budget amount
  budgetCurrency?: string;  // For budget currency
  interests: string[];
  travelStyle: string;
  startDate?: string;
  endDate?: string;
  // Manual planner additional fields
  routes?: Route[];
  accommodations?: Accommodation[];
  restaurants?: Restaurant[];
  activities?: Activity[];
}

export interface Route {
  id?: string;
  from: string;
  to: string;
  transportMode: 'flight' | 'train' | 'bus' | 'car' | 'walk';
  departureTime?: string;
  arrivalTime?: string;
  cost?: number;
  duration?: number; // in minutes
  bookingReference?: string;
  notes?: string;
}

export interface Accommodation {
  id?: string;
  name: string;
  type: 'hotel' | 'hostel' | 'apartment' | 'bnb' | 'resort';
  checkIn: string;
  checkOut: string;
  location: string;
  cost?: number;
  rating?: number;
  bookingReference?: string;
  amenities?: string[];
  notes?: string;
}

export interface Restaurant {
  id?: string;
  name: string;
  cuisine: string;
  location: string;
  date?: string;
  time?: string;
  cost?: number;
  rating?: number;
  bookingReference?: string;
  dietaryRestrictions?: string[];
  notes?: string;
}

export interface Activity {
  id?: string;
  name: string;
  category: string;
  location: string;
  date: string;
  startTime?: string;
  endTime?: string;
  cost?: number;
  rating?: number;
  bookingReference?: string;
  duration?: number; // in minutes
  notes?: string;
}

export interface TripPlanResponse {
  id: string;
  destination: string;
  duration: number;
  totalBudget: number;
  itinerary: DayPlan[];
  recommendations: Recommendation[];
}

export interface DayPlan {
  day: number;
  date: string;
  theme: string;
  activities: PlannedActivity[];
  estimatedCost: number;
}

export interface PlannedActivity {
  id: string;
  name: string;
  description: string;
  startTime: string;
  endTime: string;
  location: string;
  category: string;
  cost: number;
  rating?: number;
  tips?: string[];
}

export interface Recommendation {
  type: 'restaurant' | 'attraction' | 'activity' | 'transport' | 'accommodation';
  name: string;
  description: string;
  location: string;
  rating: number;
  priceRange: string;
  imageUrl?: string;
}

export interface ChatResponse {
  response: string;
  /** 'fallback' when the model was unreachable and a canned answer was used. */
  source: 'model' | 'fallback';
  timestamp: string;
}

@Injectable({
  providedIn: 'root'
})
export class AiService {
  private apiUrl = `${environment.apiUrl}/api/v1/ai`;

  constructor(private http: HttpClient) { }

  generateTripPlan(request: TripPlanRequest): Observable<TripPlanResponse> {
    return this.http.post<TripPlanResponse>(`${this.apiUrl}/generate-itinerary`, request);
  }

  getDestinationRecommendations(preferences: any): Observable<Recommendation[]> {
    return this.http.post<{ recommendations: Recommendation[] }>(`${this.apiUrl}/get-recommendations`, preferences)
      .pipe(map(response => response.recommendations));
  }

  chat(message: string, context?: Record<string, unknown>, tripId?: string): Observable<ChatResponse> {
    const chatPayload = {
      message: message,
      type: 'travel_assistant',
      context: context || {},
      trip_id: tripId || ''
    };
    return this.http.post<ChatResponse>(`${this.apiUrl}/chat`, chatPayload);
  }
}
