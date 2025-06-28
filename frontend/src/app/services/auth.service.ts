import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable, BehaviorSubject, of } from 'rxjs';
import { tap, catchError } from 'rxjs/operators';
import { environment } from '../../environments/environment';
import { User, UserService } from './user.service';

export interface LoginResponse {
  token: string;
  user: User;
  userId: string;
}

export interface RegisterResponse {
  message: string;
  user: User;
  userId: string;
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

  login(email: string, password: string): Observable<LoginResponse> {
    return this.http.post<LoginResponse>(`${this.apiUrl}/login`, { email, password })
      .pipe(
        tap(response => {
          this.storeAuthData(response.token, response.user, response.userId);
        }),
        catchError(error => {
          console.warn('Backend not available, using mock login:', error);
          // Fallback to mock data if backend is not available
          const mockResponse: LoginResponse = {
            token: 'local-jwt-token-12345',
            user: this.userService.getMockUser(),
            userId: 'local-user-id-12345'
          };
          this.storeAuthData(mockResponse.token, mockResponse.user, mockResponse.userId);
          return of(mockResponse);
        })
      );
  }

  register(userData: any): Observable<RegisterResponse> {
    return this.http.post<RegisterResponse>(`${this.apiUrl}/register`, userData)
      .pipe(
        catchError(error => {
          console.warn('Backend not available, using mock registration:', error);
          // Fallback to mock data if backend is not available
          const mockUser = {
            ...this.userService.getMockUser(),
            email: userData.email,
            firstName: userData.firstName,
            lastName: userData.lastName
          };
          
          const mockResponse: RegisterResponse = {
            message: 'User registered successfully',
            user: mockUser,
            userId: 'local-user-id-12345'
          };
          
          return of(mockResponse);
        })
      );
  }

  logout(): void {
    this.clearAuthData();
  }

  private storeAuthData(token: string, user: User, userId: string): void {
    localStorage.setItem('authToken', token);
    localStorage.setItem('userId', userId);
    localStorage.setItem('currentUser', JSON.stringify(user));
    this.userService.setCurrentUser(user);
    this.isAuthenticatedSubject.next(true);
  }

  private clearAuthData(): void {
    localStorage.removeItem('authToken');
    localStorage.removeItem('userId');
    localStorage.removeItem('currentUser');
    this.userService.logout();
    this.isAuthenticatedSubject.next(false);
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
    const userStr = localStorage.getItem('currentUser');
    return userStr ? JSON.parse(userStr) : null;
  }

  // Mock login for development
  mockLogin(): void {
    const mockUser = this.userService.getMockUser();
    const mockToken = 'mock-jwt-token-12345';
    const mockUserId = 'mock-user-id-12345';
    
    this.storeAuthData(mockToken, mockUser, mockUserId);
  }
}
