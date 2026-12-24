// Imports
import { HttpClient } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Observable, catchError, switchMap, tap, throwError } from 'rxjs';
import { User } from './auth.models';

// Keep key
const KEY = 'ps_token';

// A service that the whole app can share
@Injectable({ providedIn: 'root' })

// The auth store class
export class AuthStore {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);

  //  token: screen updates when it changes
  private _token = signal(sessionStorage.getItem(KEY));

  //  user: screen updates when it changes
  private _user = signal<User | null>(null);

  readonly token = this._token.asReadonly();
  readonly user = this._user.asReadonly();
  readonly role = computed(() => this._user()?.role ?? null);

  // Sign in, save the token, then load the user
  login(email: string, password: string): Observable<User> {
    // Return the result
    return this.http.post<{ token: string }>('/api/auth/login', { email, password }).pipe(
      tap(({ token }) => {
        sessionStorage.setItem(KEY, token);

        // Update  token on screen
        this._token.set(token);
      }),
      switchMap(() => this.loadUser()),
    );
  }

  // Ask the API who is signed in
  loadUser(): Observable<User> {
    // Return the result
    return this.http.get<User>('/api/auth/me').pipe(
      tap((user) => this._user.set(user)),
      catchError((err) => {
        // Run clear
        this.clear();

        // Return the result
        return throwError(() => err);
      }),
    );
  }

  // Sign out in the browser
  clear() {
    sessionStorage.removeItem(KEY);

    // Update  token on screen
    this._token.set(null);

    // Update  user on screen
    this._user.set(null);
  }
}
