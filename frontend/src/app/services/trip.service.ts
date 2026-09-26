import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { toDestination, toTrip } from '../core/mappers';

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

  getTrips(): Observable<Trip[]> {
    return this.http.get<{ trips: unknown[] }>(this.apiUrl)
      .pipe(map(response => response.trips.map(toTrip)));
  }

  getTrip(id: string): Observable<Trip> {
    return this.http.get<{ trip: unknown }>(`${this.apiUrl}/${id}`)
      .pipe(map(response => toTrip(response.trip)));
  }

  updateTrip(id: string, trip: Partial<Trip>): Observable<Trip> {
    const body = {
      title: trip.title,
      description: trip.description,
      destination: trip.destination,
      start_date: trip.startDate,
      end_date: trip.endDate,
      budget: trip.budget
    };
    return this.http.put<{ trip: unknown }>(`${this.apiUrl}/${id}`, body)
      .pipe(map(response => toTrip(response.trip)));
  }

  deleteTrip(id: string): Observable<unknown> {
    return this.http.delete(`${this.apiUrl}/${id}`);
  }

  getDestinations(): Observable<Destination[]> {
    return this.http.get<{ destinations: unknown[] }>(`${this.discoverApiUrl}/destinations`)
      .pipe(map(response => response.destinations.map(toDestination)));
  }

  searchDestinations(query: string, filters?: { category?: string; budget?: string; region?: string }): Observable<Destination[]> {
    return this.http.post<{ destinations: unknown[] }>(`${this.discoverApiUrl}/search`, { query, filters: filters || {} })
      .pipe(map(response => response.destinations.map(toDestination)));
  }

  getPlacesByCity(city: string): Observable<any[]> {
    return this.http.get<{ places: any[] }>(`${this.discoverApiUrl}/places/${encodeURIComponent(city)}`)
      .pipe(map(response => response.places));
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

  /** Saves a planner form as a trip. The optional planner sections are kept in metadata. */
  createTripFromPlan(tripPlan: any): Observable<Trip> {
    const startDate = tripPlan.startDate || new Date().toISOString().slice(0, 10);
    const endDate = tripPlan.endDate || this.addDays(startDate, Math.max((tripPlan.duration || 1) - 1, 0));

    const tripData = {
      title: tripPlan.destination + ' Trip',
      destination: tripPlan.destination,
      start_date: startDate,
      end_date: endDate,
      budget: tripPlan.budgetAmount ?? (typeof tripPlan.budget === 'number' ? tripPlan.budget : 0),
      currency: tripPlan.budgetCurrency || 'USD',
      interests: tripPlan.interests || [],
      travel_style: tripPlan.travelStyle || 'cultural',
      type: 'manual',
      metadata: {
        routes: tripPlan.routes || [],
        accommodations: tripPlan.accommodations || [],
        restaurants: tripPlan.restaurants || [],
        activities: tripPlan.activities || []
      }
    };

    return this.http.post<{ trip: unknown }>(this.apiUrl, tripData)
      .pipe(map(response => toTrip(response.trip)));
  }

  private addDays(isoDate: string, days: number): string {
    const date = new Date(`${isoDate}T00:00:00Z`);
    date.setUTCDate(date.getUTCDate() + days);
    return date.toISOString().slice(0, 10);
  }
}
