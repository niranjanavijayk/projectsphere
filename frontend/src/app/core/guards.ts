import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';
import { Role, homeFor } from './auth.models';
import { AuthStore } from './auth.store';

export const authGuard: CanActivateFn = () => {
  const auth = inject(AuthStore);
  const login = inject(Router).parseUrl('/login');
  if (!auth.token()) return login;
  if (auth.user()) return true;
  // Page was refreshed: the token survived, so fetch the user again.
  return auth.loadUser().pipe(
    map(() => true),
    catchError(() => of(login)),
  );
};

export const roleGuard =
  (...allowed: Role[]): CanActivateFn =>
  () => {
    const router = inject(Router);
    const role = inject(AuthStore).role();
    if (!role) return router.parseUrl('/login');
    return allowed.includes(role) || router.parseUrl(homeFor(role));
  };
