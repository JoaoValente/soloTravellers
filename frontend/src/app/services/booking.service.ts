import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../environments/environment';

export interface BookingRequest {
  type: 'hotel' | 'restaurant';
  name: string;
  location: string;
  date: string;
  time?: string;
  guests?: number;
  rooms?: number;
  checkIn?: string;
  checkOut?: string;
  specialRequests?: string;
}

export interface Booking {
  id: string;
  type: 'hotel' | 'restaurant';
  name: string;
  location: string;
  date: string;
  time?: string;
  guests?: number;
  rooms?: number;
  checkIn?: string;
  checkOut?: string;
  specialRequests?: string;
  status: 'confirmed' | 'pending' | 'cancelled';
  confirmationNumber?: string;
  totalPrice?: number;
  createdAt: string;
}

@Injectable({
  providedIn: 'root'
})
export class BookingService {
  private apiUrl = `${environment.apiUrl}/api/v1/bookings`;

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

  bookHotel(hotelData: BookingRequest): Observable<Booking> {
    return this.http.post<Booking>(`${this.apiUrl}/hotels`, hotelData, { headers: this.getHeaders() });
  }

  bookRestaurant(restaurantData: BookingRequest): Observable<Booking> {
    return this.http.post<Booking>(`${this.apiUrl}/restaurants`, restaurantData, { headers: this.getHeaders() });
  }

  getBookings(): Observable<Booking[]> {
    return this.http.get<Booking[]>(this.apiUrl, { headers: this.getHeaders() });
  }

  getBooking(id: string): Observable<Booking> {
    return this.http.get<Booking>(`${this.apiUrl}/${id}`, { headers: this.getHeaders() });
  }

  cancelBooking(id: string): Observable<any> {
    return this.http.delete(`${this.apiUrl}/${id}`, { headers: this.getHeaders() });
  }

  // Mock data for development
  getMockBookings(): Booking[] {
    return [
      {
        id: '1',
        type: 'hotel',
        name: 'Hotel Paris',
        location: 'Paris, France',
        date: '2024-07-15',
        checkIn: '2024-07-15',
        checkOut: '2024-07-18',
        rooms: 1,
        status: 'confirmed',
        confirmationNumber: 'HP123456',
        totalPrice: 450,
        createdAt: '2024-07-10'
      },
      {
        id: '2',
        type: 'restaurant',
        name: 'Le Bernardin',
        location: 'Paris, France',
        date: '2024-07-16',
        time: '19:30',
        guests: 2,
        status: 'confirmed',
        confirmationNumber: 'LB789012',
        totalPrice: 120,
        createdAt: '2024-07-10'
      }
    ];
  }
}
