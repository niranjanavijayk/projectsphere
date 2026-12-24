// Imports
import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, throwError } from 'rxjs';
import { AuthStore } from './auth.store';

export const authInterceptor: HttpInterceptorFn = (req, next) => {
  // Keep auth
  const auth = inject(AuthStore);

  // Keep router
  const router = inject(Router);

  // Keep token
  const token = auth.token();

  // Only our own API gets the token.
  // Add the token to our API calls
  if (token && req.url.startsWith('/api/')) {
    req = req.clone({ setHeaders: { Authorization: `Bearer ${token}` } });
  }

  // Return the result
  return next(req).pipe(
    catchError((err: HttpErrorResponse) => {
      // A 401 from login means wrong password, not an expired session.
      // Session expired: clear it and go to login
      if (err.status === 401 && !req.url.endsWith('/auth/login')) {
        auth.clear();
        router.navigateByUrl('/login');
      }

      // Return the result
      return throwError(() => err);
    }),
  );
};
