import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { map } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { toReservation } from '../core/mappers';

/**
 * A hotel stay or restaurant table the traveller has reserved elsewhere and
 * records against a trip. There is no booking provider integration yet, so
 * nothing here books anything on the traveller's behalf.
 */
export interface Reservation {
  id: string;
  tripId: string;
  type: 'hotel' | 'restaurant';
  name: string;
  address: string;
  city: string;
  /** Hotels */
  checkIn: string;
  checkOut: string;
  rooms: number;
  /** Restaurants */
  date: string;
  time: string;
  guests: number;
  totalCost: number;
  currency: string;
  status: 'pending' | 'confirmed' | 'cancelled';
  confirmationNumber: string;
  specialRequests: string;
  createdAt: string;
}

export interface HotelReservationInput {
  tripId?: string;
  name: string;
  address?: string;
  city?: string;
  checkIn: string;
  checkOut: string;
  rooms?: number;
  guests?: number;
  totalCost?: number;
  currency?: string;
  confirmationNumber?: string;
  specialRequests?: string;
}

export interface RestaurantReservationInput {
  tripId?: string;
  name: string;
  address?: string;
  city?: string;
  date: string;
  time: string;
  guests?: number;
  totalCost?: number;
  currency?: string;
  confirmationNumber?: string;
  specialRequests?: string;
}

@Injectable({
  providedIn: 'root'
})
export class BookingService {
  private apiUrl = `${environment.apiUrl}/api/v1/bookings`;

  constructor(private http: HttpClient) { }

  getReservations(): Observable<Reservation[]> {
    return this.http.get<{ bookings: unknown[] }>(this.apiUrl)
      .pipe(map(response => response.bookings.map(toReservation)));
  }

  getTripReservations(tripId: string): Observable<Reservation[]> {
    return this.http.get<{ bookings: unknown[] }>(`${this.apiUrl}/trip/${encodeURIComponent(tripId)}`)
      .pipe(map(response => response.bookings.map(toReservation)));
  }

  addHotel(input: HotelReservationInput): Observable<Reservation> {
    const body = {
      trip_id: input.tripId || '',
      name: input.name,
      address: input.address || '',
      city: input.city || '',
      check_in: input.checkIn,
      check_out: input.checkOut,
      rooms: input.rooms || 1,
      guests: input.guests || 1,
      total_price: input.totalCost || 0,
      currency: input.currency || 'USD',
      confirmation_number: input.confirmationNumber || '',
      special_requests: input.specialRequests || ''
    };
    return this.http.post<{ booking: unknown }>(`${this.apiUrl}/hotels`, body)
      .pipe(map(response => toReservation(response.booking)));
  }

  addRestaurant(input: RestaurantReservationInput): Observable<Reservation> {
    const body = {
      trip_id: input.tripId || '',
      name: input.name,
      address: input.address || '',
      city: input.city || '',
      date: input.date,
      time: input.time,
      guests: input.guests || 1,
      total_price: input.totalCost || 0,
      currency: input.currency || 'USD',
      confirmation_number: input.confirmationNumber || '',
      special_requests: input.specialRequests || ''
    };
    return this.http.post<{ booking: unknown }>(`${this.apiUrl}/restaurants`, body)
      .pipe(map(response => toReservation(response.booking)));
  }

  confirm(id: string): Observable<Reservation> {
    return this.http.post<{ booking: unknown }>(`${this.apiUrl}/${encodeURIComponent(id)}/confirm`, {})
      .pipe(map(response => toReservation(response.booking)));
  }

  cancel(id: string): Observable<Reservation> {
    return this.http.delete<{ booking: unknown }>(`${this.apiUrl}/${encodeURIComponent(id)}`)
      .pipe(map(response => toReservation(response.booking)));
  }
}
