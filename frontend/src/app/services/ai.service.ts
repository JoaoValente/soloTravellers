import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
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

@Injectable({
  providedIn: 'root'
})
export class AiService {
  private apiUrl = `${environment.apiUrl}/api/v1/ai`;

  constructor(private http: HttpClient) { }

  private getHeaders(): HttpHeaders {
    const token = localStorage.getItem('authToken');
    const userId = localStorage.getItem('userId');
    return new HttpHeaders({
      'Content-Type': 'application/json',
      'Authorization': token ? `Bearer ${token}` : '',
      'X-User-ID': userId || ''
    });
  }

  generateTripPlan(request: TripPlanRequest): Observable<TripPlanResponse> {
    return this.http.post<TripPlanResponse>(`${this.apiUrl}/generate-itinerary`, request, { headers: this.getHeaders() });
  }

  getDestinationRecommendations(preferences: any): Observable<Recommendation[]> {
    return this.http.post<Recommendation[]>(`${this.apiUrl}/get-recommendations`, preferences, { headers: this.getHeaders() });
  }

  getRouteInfo(tripData: any): Observable<any> {
    return this.http.post<any>(`${this.apiUrl}/get-route-info`, tripData, { headers: this.getHeaders() });
  }

  chat(message: string, context?: any, tripId?: string): Observable<any> {
    const chatPayload = {
      message: message,
      type: 'travel_assistant',
      context: context || {},
      trip_id: tripId || ''
    };
    return this.http.post<any>(`${this.apiUrl}/chat`, chatPayload, { headers: this.getHeaders() });
  }

  // Mock data for development
  getMockTripPlan(destination: string, duration: number): TripPlanResponse {
    return {
      id: 'mock-plan-1',
      destination: destination,
      duration: duration,
      totalBudget: duration * 120,
      itinerary: this.generateMockItinerary(destination, duration),
      recommendations: this.generateMockRecommendations(destination)
    };
  }

  private generateMockItinerary(destination: string, duration: number): DayPlan[] {
    const plans: DayPlan[] = [];
    
    for (let day = 1; day <= duration; day++) {
      const date = new Date();
      date.setDate(date.getDate() + day - 1);
      
      plans.push({
        day: day,
        date: date.toISOString().split('T')[0],
        theme: this.getDayTheme(day, destination),
        activities: this.generateMockActivities(day, destination),
        estimatedCost: 100 + Math.random() * 40
      });
    }
    
    return plans;
  }

  private getDayTheme(day: number, destination: string): string {
    const themes: { [key: string]: string[] } = {
      'Paris': ['Iconic Landmarks', 'Art & Culture', 'Food & Romance', 'Hidden Gems', 'Shopping & Relaxation'],
      'Tokyo': ['Traditional Culture', 'Modern Tokyo', 'Food Adventure', 'Pop Culture', 'Gardens & Temples'],
      'Barcelona': ['Gaudí Architecture', 'Beach & Relaxation', 'Food & Markets', 'Art & Museums', 'Nightlife']
    };
    
    const cityThemes = themes[destination] || ['Exploration', 'Culture', 'Food', 'Adventure', 'Relaxation'];
    return cityThemes[(day - 1) % cityThemes.length];
  }

  private generateMockActivities(day: number, destination: string): PlannedActivity[] {
    const activities: PlannedActivity[] = [
      {
        id: `activity-${day}-1`,
        name: 'Morning Exploration',
        description: `Start your day exploring the heart of ${destination}`,
        startTime: '09:00',
        endTime: '11:30',
        location: 'City Center',
        category: 'Sightseeing',
        cost: 25,
        rating: 4.5,
        tips: ['Arrive early to avoid crowds', 'Bring comfortable walking shoes']
      },
      {
        id: `activity-${day}-2`,
        name: 'Local Lunch Experience',
        description: 'Try authentic local cuisine at a recommended restaurant',
        startTime: '12:00',
        endTime: '13:30',
        location: 'Local District',
        category: 'Food',
        cost: 35,
        rating: 4.3,
        tips: ['Ask for daily specials', 'Try the local wine pairing']
      },
      {
        id: `activity-${day}-3`,
        name: 'Afternoon Cultural Visit',
        description: 'Visit a museum or cultural site',
        startTime: '14:00',
        endTime: '17:00',
        location: 'Cultural Quarter',
        category: 'Culture',
        cost: 15,
        rating: 4.7,
        tips: ['Check for student discounts', 'Audio guide recommended']
      }
    ];

    return activities;
  }

  private generateMockRecommendations(destination: string): Recommendation[] {
    return [
      {
        type: 'restaurant',
        name: 'Local Favorite Bistro',
        description: 'Authentic local cuisine with great atmosphere',
        location: 'Downtown',
        rating: 4.6,
        priceRange: '$$',
        imageUrl: ''
      },
      {
        type: 'attraction',
        name: 'Must-See Landmark',
        description: 'Iconic attraction that defines the city',
        location: 'City Center',
        rating: 4.8,
        priceRange: '$',
        imageUrl: ''
      },
      {
        type: 'activity',
        name: 'Walking Tour',
        description: 'Guided tour of hidden gems and local spots',
        location: 'Various',
        rating: 4.7,
        priceRange: '$',
        imageUrl: ''
      }
    ];
  }
}
