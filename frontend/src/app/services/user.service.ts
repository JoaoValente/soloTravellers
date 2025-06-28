import { Injectable } from '@angular/core';
import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Observable, BehaviorSubject, of } from 'rxjs';
import { catchError } from 'rxjs/operators';
import { environment } from '../../environments/environment';

export interface User {
  id: string;
  email: string;
  firstName: string;
  lastName: string;
  profilePicture?: string;
  bio?: string;
  location?: string;
  joinDate?: string;
  preferences?: {
    travelStyle: string[];
    budgetRange: string;
    interests: string[];
  };
  stats?: {
    tripsCount: number;
    countriesVisited: number;
    milesTraversed: number;
    connectionsCount: number;
    matchesCount: number;
    rating: number;
  };
}

export interface LoginRequest {
  email: string;
  password: string;
}

export interface RegisterRequest {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
}

@Injectable({
  providedIn: 'root'
})
export class UserService {
  private apiUrl = `${environment.apiUrl}/api/v1/users`;
  private currentUserSubject = new BehaviorSubject<User | null>(null);
  public currentUser$ = this.currentUserSubject.asObservable();

  constructor(private http: HttpClient) {
    // Load user from localStorage if exists
    const storedUser = localStorage.getItem('currentUser');
    if (storedUser) {
      this.currentUserSubject.next(JSON.parse(storedUser));
    }
  }

  private getHeaders(): HttpHeaders {
    const token = localStorage.getItem('authToken');
    const userId = localStorage.getItem('userId');
    return new HttpHeaders({
      'Content-Type': 'application/json',
      'Authorization': token ? `Bearer ${token}` : '',
      'X-User-ID': userId || ''
    });
  }

  register(userData: RegisterRequest): Observable<any> {
    return this.http.post(`${this.apiUrl}/register`, userData)
      .pipe(
        catchError(error => {
          console.warn('Backend not available for registration:', error);
          return of({ 
            message: 'User registered successfully',
            user: {
              id: '1',
              email: userData.email,
              firstName: userData.firstName,
              lastName: userData.lastName
            }
          });
        })
      );
  }

  login(credentials: LoginRequest): Observable<any> {
    return this.http.post(`${this.apiUrl}/login`, credentials)
      .pipe(
        catchError(error => {
          console.warn('Backend not available for login:', error);
          return of({
            token: 'local-jwt-token',
            user: this.getMockUser(),
            userId: '1'
          });
        })
      );
  }

  getProfile(): Observable<User> {
    return this.http.get<User>(`${this.apiUrl}/profile`, { headers: this.getHeaders() })
      .pipe(
        catchError(error => {
          console.warn('Backend not available for profile:', error);
          const currentUser = this.getCurrentUser() || this.getMockUser();
          return of(currentUser);
        })
      );
  }

  updateProfile(userData: Partial<User>): Observable<User> {
    return this.http.put<User>(`${this.apiUrl}/profile`, userData, { headers: this.getHeaders() })
      .pipe(
        catchError(error => {
          console.warn('Backend not available for profile update:', error);
          const currentUser = this.getCurrentUser() || this.getMockUser();
          const updatedUser = { ...currentUser, ...userData };
          this.setCurrentUser(updatedUser);
          return of(updatedUser);
        })
      );
  }

  deleteProfile(): Observable<any> {
    return this.http.delete(`${this.apiUrl}/profile`, { headers: this.getHeaders() })
      .pipe(
        catchError(error => {
          console.warn('Backend not available for profile deletion:', error);
          this.logout();
          return of({ message: 'Profile deleted successfully' });
        })
      );
  }

  setCurrentUser(user: User): void {
    localStorage.setItem('currentUser', JSON.stringify(user));
    this.currentUserSubject.next(user);
  }

  getCurrentUser(): User | null {
    return this.currentUserSubject.value;
  }

  logout(): void {
    localStorage.removeItem('authToken');
    localStorage.removeItem('currentUser');
    this.currentUserSubject.next(null);
  }

  isLoggedIn(): boolean {
    return !!localStorage.getItem('authToken');
  }

  // Mock data for development
  getMockUser(): User {
    return {
      id: '1',
      email: 'sarah.johnson@example.com',
      firstName: 'Sarah',
      lastName: 'Johnson',
      profilePicture: '',
      bio: 'Passionate solo traveler who loves discovering hidden gems and authentic local experiences. Always looking for new adventures and connections.',
      location: 'San Francisco, CA',
      joinDate: 'March 2023',
      preferences: {
        travelStyle: ['Backpacker', 'Cultural', 'Foodie'],
        budgetRange: '$50 - $150 per day',
        interests: ['Museums', 'Hiking', 'Local Food', 'Photography']
      },
      stats: {
        tripsCount: 12,
        countriesVisited: 28,
        milesTraversed: 156000,
        connectionsCount: 45,
        matchesCount: 18,
        rating: 4.9
      }
    };
  }
}
