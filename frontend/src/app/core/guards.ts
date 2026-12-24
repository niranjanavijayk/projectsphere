// Imports
import { inject } from '@angular/core';
import { CanActivateFn, Router } from '@angular/router';
import { catchError, map, of } from 'rxjs';
import { Role, homeFor } from './auth.models';
import { AuthStore } from './auth.store';

// Only signed-in users can open the screen
export const authGuard: CanActivateFn = () => {
  // Keep auth
  const auth = inject(AuthStore);

  // Keep login
  const login = inject(Router).parseUrl('/login');

  // Check the condition
  if (!auth.token()) return login;

  // Check the condition
  if (auth.user()) return true;
  // Page was refreshed: the token survived, so fetch the user again.
  return auth.loadUser().pipe(
    map(() => true),
    catchError(() => of(login)),
  );
};

// Only the listed roles can open the screen
export const roleGuard =
  (...allowed: Role[]): CanActivateFn =>
  () => {
    // Keep router
    const router = inject(Router);

    // Keep role
    const role = inject(AuthStore).role();

    // Check the condition
    if (!role) return router.parseUrl('/login');

    // Return the result
    return allowed.includes(role) || router.parseUrl(homeFor(role));
  };
