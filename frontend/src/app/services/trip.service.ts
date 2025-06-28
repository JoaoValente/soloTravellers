import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface Trip {
  id: string;
  title: string;
  destination: string;
  startDate: string;
  endDate: string;
  status: 'upcoming' | 'ongoing' | 'completed' | 'cancelled';
  description?: string;
  budget?: number;
  imageUrl?: string;
  activities?: Activity[];
  itinerary?: DayItinerary[];
}

export interface Activity {
  id: string;
  name: string;
  description: string;
  time: string;
  duration: number;
  location: string;
  category: string;
  cost?: number;
}

export interface DayItinerary {
  day: number;
  date: string;
  activities: Activity[];
}

export interface Destination {
  id: string;
  name: string;
  country: string;
  region: string;
  description: string;
  imageUrl: string;
  rating: number;
  reviewCount: number;
  priceRange: string;
  categories: string[];
  popular: boolean;
  trending: boolean;
}

@Injectable({
  providedIn: 'root'
})
export class TripService {
  private apiUrl = `${environment.apiUrl}/api/v1/trips`;
  private discoverApiUrl = `${environment.apiUrl}/api/v1/discover`;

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

  getTrips(): Observable<Trip[]> {
    return this.http.get<Trip[]>(this.apiUrl, { headers: this.getHeaders() });
  }

  getTrip(id: string): Observable<Trip> {
    return this.http.get<Trip>(`${this.apiUrl}/${id}`, { headers: this.getHeaders() });
  }

  createTrip(trip: Partial<Trip>): Observable<Trip> {
    return this.http.post<Trip>(this.apiUrl, trip, { headers: this.getHeaders() });
  }

  updateTrip(id: string, trip: Partial<Trip>): Observable<Trip> {
    return this.http.put<Trip>(`${this.apiUrl}/${id}`, trip, { headers: this.getHeaders() });
  }

  deleteTrip(id: string): Observable<any> {
    return this.http.delete(`${this.apiUrl}/${id}`, { headers: this.getHeaders() });
  }

  getDestinations(): Observable<Destination[]> {
    return this.http.get<Destination[]>(`${this.discoverApiUrl}/destinations`, { headers: this.getHeaders() });
  }

  searchDestinations(query: string, filters?: any): Observable<Destination[]> {
    const searchPayload = {
      query: query,
      filters: filters || {}
    };
    return this.http.post<Destination[]>(`${this.discoverApiUrl}/search`, searchPayload, { headers: this.getHeaders() });
  }

  getPlacesByCity(city: string): Observable<any[]> {
    return this.http.get<any[]>(`${this.discoverApiUrl}/places/${city}`, { headers: this.getHeaders() });
  }

  // Mock data for development
  getMockTrips(): Trip[] {
    return [
      {
        id: '1',
        title: 'European Adventure',
        destination: 'Paris, France',
        startDate: '2024-07-15',
        endDate: '2024-07-22',
        status: 'upcoming',
        description: 'Exploring the City of Light',
        budget: 2500,
        imageUrl: '',
        activities: []
      },
      {
        id: '2',
        title: 'Tokyo Discovery',
        destination: 'Tokyo, Japan',
        startDate: '2024-09-10',
        endDate: '2024-09-17',
        status: 'upcoming',
        description: 'Modern culture meets tradition',
        budget: 3000,
        imageUrl: '',
        activities: []
      },
      {
        id: '3',
        title: 'Barcelona Getaway',
        destination: 'Barcelona, Spain',
        startDate: '2024-05-20',
        endDate: '2024-05-27',
        status: 'completed',
        description: 'Art, food, and Mediterranean vibes',
        budget: 1800,
        imageUrl: '',
        activities: []
      }
    ];
  }

  getMockDestinations(): Destination[] {
    return [
      {
        id: '1',
        name: 'Paris',
        country: 'France',
        region: 'Europe',
        description: 'City of lights with iconic landmarks and romantic atmosphere.',
        imageUrl: '',
        rating: 4.8,
        reviewCount: 2100,
        priceRange: 'From $80/day',
        categories: ['Culture', 'Food'],
        popular: true,
        trending: true
      },
      {
        id: '2',
        name: 'Tokyo',
        country: 'Japan',
        region: 'Asia',
        description: 'Modern metropolis blending tradition with cutting-edge technology.',
        imageUrl: '',
        rating: 4.7,
        reviewCount: 1850,
        priceRange: 'From $90/day',
        categories: ['Culture', 'Technology', 'Food'],
        popular: true,
        trending: false
      },
      {
        id: '3',
        name: 'Barcelona',
        country: 'Spain',
        region: 'Europe',
        description: 'Artistic city with stunning architecture and vibrant nightlife.',
        imageUrl: '',
        rating: 4.6,
        reviewCount: 1600,
        priceRange: 'From $70/day',
        categories: ['Art', 'Architecture', 'Nightlife'],
        popular: false,
        trending: true
      }
    ];
  }

  createTripFromPlan(tripPlan: any): Observable<any> {
    // Convert TripPlanRequest to the format expected by the backend
    const tripData = {
      title: tripPlan.destination + ' Trip',
      destination: tripPlan.destination,
      start_date: tripPlan.startDate,
      end_date: tripPlan.endDate,
      budget: typeof tripPlan.budget === 'number' ? tripPlan.budget : tripPlan.budgetAmount,
      budget_amount: tripPlan.budgetAmount,
      budget_currency: tripPlan.budgetCurrency || 'USD',
      interests: tripPlan.interests || [],
      travel_style: tripPlan.travelStyle || 'cultural',
      type: 'manual',
      routes: tripPlan.routes || [],
      accommodations: tripPlan.accommodations || [],
      restaurants: tripPlan.restaurants || [],
      activities: tripPlan.activities || []
    };

    return this.http.post<any>(this.apiUrl, tripData, { headers: this.getHeaders() });
  }
}
