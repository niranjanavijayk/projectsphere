import { HttpClient } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Observable, catchError, switchMap, tap, throwError } from 'rxjs';
import { User } from './auth.models';

const KEY = 'ps_token';

@Injectable({ providedIn: 'root' })
export class AuthStore {
  private http = inject(HttpClient);
  private _token = signal(sessionStorage.getItem(KEY));
  private _user = signal<User | null>(null);

  readonly token = this._token.asReadonly();
  readonly user = this._user.asReadonly();
  readonly role = computed(() => this._user()?.role ?? null);

  login(email: string, password: string): Observable<User> {
    return this.http.post<{ token: string }>('/api/auth/login', { email, password }).pipe(
      tap(({ token }) => {
        sessionStorage.setItem(KEY, token);
        this._token.set(token);
      }),
      switchMap(() => this.loadUser()),
    );
  }

  loadUser(): Observable<User> {
    return this.http.get<User>('/api/auth/me').pipe(
      tap((user) => this._user.set(user)),
      catchError((err) => {
        this.clear();
        return throwError(() => err);
      }),
    );
  }

  clear() {
    sessionStorage.removeItem(KEY);
    this._token.set(null);
    this._user.set(null);
  }
}
