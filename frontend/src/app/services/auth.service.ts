import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, BehaviorSubject } from 'rxjs';
import { map, tap } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { toUser } from '../core/mappers';
import { User, UserService } from './user.service';

export interface RegisterData {
  email: string;
  password: string;
  firstName: string;
  lastName: string;
}

interface AuthResponse {
  token: string;
  user_id: string;
  user: unknown;
}

@Injectable({
  providedIn: 'root'
})
export class AuthService {
  private apiUrl = `${environment.apiUrl}/api/v1/users`;
  private isAuthenticatedSubject = new BehaviorSubject<boolean>(this.hasToken());
  public isAuthenticated$ = this.isAuthenticatedSubject.asObservable();

  constructor(
    private http: HttpClient,
    private userService: UserService
  ) {}

  private hasToken(): boolean {
    return !!localStorage.getItem('authToken');
  }

  login(email: string, password: string): Observable<User> {
    return this.http.post<AuthResponse>(`${this.apiUrl}/login`, { email, password })
      .pipe(map(response => this.storeAuthData(response)));
  }

  /** Creates the account and signs the new user in. */
  register(userData: RegisterData): Observable<User> {
    const body = {
      email: userData.email,
      password: userData.password,
      first_name: userData.firstName,
      last_name: userData.lastName
    };
    return this.http.post<AuthResponse>(`${this.apiUrl}/register`, body)
      .pipe(map(response => this.storeAuthData(response)));
  }

  logout(): void {
    localStorage.removeItem('authToken');
    localStorage.removeItem('userId');
    this.userService.logout();
    this.isAuthenticatedSubject.next(false);
  }

  private storeAuthData(response: AuthResponse): User {
    const user = toUser(response.user);
    localStorage.setItem('authToken', response.token);
    localStorage.setItem('userId', response.user_id);
    this.userService.setCurrentUser(user);
    this.isAuthenticatedSubject.next(true);
    return user;
  }

  isLoggedIn(): boolean {
    return this.hasToken();
  }

  getToken(): string | null {
    return localStorage.getItem('authToken');
  }

  getUserId(): string | null {
    return localStorage.getItem('userId');
  }

  getCurrentUser(): User | null {
    return this.userService.getCurrentUser();
  }
}
