import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { addDays, toDestination, toTrip } from '../core/mappers';
import type { TripPlanRequest, TripPlanResponse } from './ai.service';

export interface Trip {
  id: string;
  title: string;
  destination: string;
  startDate: string;
  endDate: string;
  /** Derived from the stored status and the dates. */
  status: 'upcoming' | 'ongoing' | 'completed' | 'cancelled';
  /** Status as stored: planning, confirmed, completed or cancelled. */
  storedStatus?: string;
  description?: string;
  budget?: number;
  currency?: string;
  interests?: string[];
  travelStyle?: string;
  /** 'ai_generated' or 'manual' */
  type?: string;
  imageUrl?: string;
  activities?: Activity[];
  itinerary?: DayItinerary[];
  /** Extras saved by the manual planner: routes, accommodations, restaurants, activities. */
  metadata?: Record<string, any>;
  createdAt?: string;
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
  latitude?: number;
  longitude?: number;
}

/** Fields the trip edit form can change. */
export interface TripUpdate {
  title?: string;
  description?: string;
  destination?: string;
  startDate?: string;
  endDate?: string;
  budget?: number;
  currency?: string;
  /** Stored status: planning, confirmed, completed, cancelled */
  status?: 'planning' | 'confirmed' | 'completed' | 'cancelled';
}

/** An itinerary item as the trip API accepts it. */
export interface NewItineraryItem {
  day: number;
  time: string;
  title: string;
  description: string;
  location: { address: string; city: string };
  category: string;
  cost: number;
  duration: number;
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
    return this.http.get<{ trip: unknown }>(`${this.apiUrl}/${encodeURIComponent(id)}`)
      .pipe(map(response => toTrip(response.trip)));
  }

  updateTrip(id: string, update: TripUpdate): Observable<Trip> {
    const body: Record<string, unknown> = {};
    if (update.title !== undefined) body['title'] = update.title;
    if (update.description !== undefined) body['description'] = update.description;
    if (update.destination !== undefined) body['destination'] = update.destination;
    if (update.startDate !== undefined) body['start_date'] = update.startDate;
    if (update.endDate !== undefined) body['end_date'] = update.endDate;
    if (update.budget !== undefined) body['budget'] = update.budget;
    if (update.currency !== undefined) body['currency'] = update.currency;
    if (update.status !== undefined) body['status'] = update.status;
    return this.http.put<{ trip: unknown }>(`${this.apiUrl}/${encodeURIComponent(id)}`, body)
      .pipe(map(response => toTrip(response.trip)));
  }

  deleteTrip(id: string): Observable<unknown> {
    return this.http.delete(`${this.apiUrl}/${encodeURIComponent(id)}`);
  }

  addItineraryItem(tripId: string, item: NewItineraryItem): Observable<Trip> {
    return this.http.post<{ trip: unknown }>(`${this.apiUrl}/${encodeURIComponent(tripId)}/itinerary`, item)
      .pipe(map(response => toTrip(response.trip)));
  }

  removeItineraryItem(tripId: string, itemId: string): Observable<Trip> {
    return this.http.delete<{ trip: unknown }>(
      `${this.apiUrl}/${encodeURIComponent(tripId)}/itinerary/${encodeURIComponent(itemId)}`
    ).pipe(map(response => toTrip(response.trip)));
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

  /** Saves the manual planner form as a trip. The optional planner sections are kept in metadata. */
  createTripFromPlan(tripPlan: TripPlanRequest & { title?: string }): Observable<Trip> {
    const { startDate, endDate } = this.resolveDates(tripPlan);

    const tripData = {
      title: tripPlan.title?.trim() || `${tripPlan.destination} Trip`,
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

  /** Saves an AI-generated plan, itinerary included, as a new trip. */
  saveGeneratedPlan(plan: TripPlanResponse, request: TripPlanRequest): Observable<Trip> {
    const { startDate, endDate } = this.resolveDates({ ...request, duration: plan.duration || request.duration });

    const itinerary: NewItineraryItem[] = plan.itinerary.flatMap(day =>
      day.activities.map(activity => ({
        day: day.day,
        time: activity.startTime || '',
        title: activity.name,
        description: [activity.description, ...(activity.tips ?? [])].filter(Boolean).join(' Tip: '),
        location: { address: activity.location || '', city: plan.destination },
        category: activity.category || 'Sightseeing',
        cost: activity.cost || 0,
        duration: minutesBetween(activity.startTime, activity.endTime)
      }))
    );

    const tripData = {
      title: `${plan.destination} Trip`,
      description: plan.itinerary.map(d => `Day ${d.day}: ${d.theme}`).join(' · '),
      destination: plan.destination,
      start_date: startDate,
      end_date: endDate,
      budget: request.budgetAmount ?? plan.totalBudget ?? 0,
      currency: request.budgetCurrency || 'USD',
      interests: request.interests || [],
      travel_style: request.travelStyle || 'cultural',
      type: 'ai_generated',
      itinerary,
      metadata: {
        themes: plan.itinerary.map(d => d.theme),
        recommendations: plan.recommendations || []
      }
    };

    return this.http.post<{ trip: unknown }>(this.apiUrl, tripData)
      .pipe(map(response => toTrip(response.trip)));
  }

  /** Start and end dates for a new trip: the ones given, else from today for `duration` days. */
  private resolveDates(plan: { startDate?: string; endDate?: string; duration?: number }): { startDate: string; endDate: string } {
    const startDate = plan.startDate || new Date().toISOString().slice(0, 10);
    const endDate = plan.endDate || addDays(startDate, Math.max((plan.duration || 1) - 1, 0));
    return { startDate, endDate };
  }
}

/** "09:00", "11:30" -> 150. Returns 0 when either time is missing or malformed. */
function minutesBetween(start?: string, end?: string): number {
  const toMinutes = (t?: string) => {
    const match = /^(\d{1,2}):(\d{2})$/.exec(t ?? '');
    return match ? Number(match[1]) * 60 + Number(match[2]) : NaN;
  };
  const diff = toMinutes(end) - toMinutes(start);
  return Number.isFinite(diff) && diff > 0 ? diff : 0;
}
