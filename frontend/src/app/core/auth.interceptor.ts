import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { environment } from '../../environments/environment';
import { AuthService } from '../services/auth.service';

// Login and register legitimately answer 401/409, which must reach the form.
const PUBLIC_AUTH_PATHS = ['/users/login', '/users/register'];

/**
 * Attaches the JWT to API requests and sends the user to the login page when
 * the gateway says the session is no longer valid.
 */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  if (!req.url.startsWith(`${environment.apiUrl}/api/`)) {
    return next(req);
  }

  const auth = inject(AuthService);
  const router = inject(Router);
  const token = auth.getToken();
  const authorised = token ? req.clone({ setHeaders: { Authorization: `Bearer ${token}` } }) : req;

  return next(authorised).pipe(
    catchError((error: unknown) => {
      const isPublicAuthCall = PUBLIC_AUTH_PATHS.some(path => req.url.endsWith(path));
      if (error instanceof HttpErrorResponse && error.status === 401 && !isPublicAuthCall) {
        auth.logout();
        router.navigate(['/login'], { queryParams: { returnUrl: router.url } });
      }
      return throwError(() => error);
    })
  );
};
