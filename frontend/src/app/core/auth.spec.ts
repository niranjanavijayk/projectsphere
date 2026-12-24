// TEST: checks authentication and roles

import { provideHttpClient, withInterceptors, HttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Router, UrlTree, provideRouter } from '@angular/router';
import { AuthStore } from './auth.store';
import { authGuard } from './guards';
import { authInterceptor } from './interceptors';

describe('auth', () => {
  let http: HttpTestingController;

  beforeEach(() => {
    sessionStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([]),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    http = TestBed.inject(HttpTestingController);
  });

  it('logs in, loads the user and sends the token', () => {
    const store = TestBed.inject(AuthStore);
    store.login('a@b.com', 'pw').subscribe();
    http.expectOne('/api/auth/login').flush({ token: 't1' });
    const me = http.expectOne('/api/auth/me');
    expect(me.request.headers.get('Authorization')).toBe('Bearer t1');
    me.flush({ id: 1, name: 'A', email: 'a@b.com', role: 'org_admin', is_active: true });
    expect(store.role()).toBe('org_admin');
  });

  it('clears the session on 401', () => {
    sessionStorage.setItem('ps_token', 'old');
    const store = TestBed.inject(AuthStore);
    vi.spyOn(TestBed.inject(Router), 'navigateByUrl').mockResolvedValue(true);
    TestBed.inject(HttpClient).get('/api/projects').subscribe({ error: () => {} });
    http.expectOne('/api/projects').flush({}, { status: 401, statusText: 'Unauthorized' });
    expect(store.token()).toBeNull();
  });

  it('guard sends a signed-out visitor to login', () => {
    const result = TestBed.runInInjectionContext(() => authGuard({} as never, {} as never));
    expect(String(result as UrlTree)).toBe('/login');
  });
});
