import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, BehaviorSubject } from 'rxjs';
import { map, tap } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { toProfileUpdate, toUser } from '../core/mappers';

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

@Injectable({
  providedIn: 'root'
})
export class UserService {
  private apiUrl = `${environment.apiUrl}/api/v1/users`;
  private currentUserSubject = new BehaviorSubject<User | null>(this.loadStoredUser());
  public currentUser$ = this.currentUserSubject.asObservable();

  constructor(private http: HttpClient) {}

  private loadStoredUser(): User | null {
    try {
      const stored = localStorage.getItem('currentUser');
      return stored ? JSON.parse(stored) : null;
    } catch {
      return null;
    }
  }

  getProfile(): Observable<User> {
    return this.http.get<{ user: unknown }>(`${this.apiUrl}/profile`).pipe(
      map(response => toUser(response.user)),
      tap(user => this.setCurrentUser(user))
    );
  }

  updateProfile(userData: Partial<User>): Observable<User> {
    return this.http.put<{ user: unknown }>(`${this.apiUrl}/profile`, toProfileUpdate(userData)).pipe(
      map(response => toUser(response.user)),
      tap(user => this.setCurrentUser(user))
    );
  }

  changePassword(currentPassword: string, newPassword: string): Observable<unknown> {
    return this.http.put(`${this.apiUrl}/password`, { current_password: currentPassword, new_password: newPassword });
  }

  deleteProfile(): Observable<unknown> {
    return this.http.delete(`${this.apiUrl}/profile`).pipe(tap(() => this.logout()));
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
}
