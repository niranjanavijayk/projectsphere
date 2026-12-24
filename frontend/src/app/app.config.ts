// Imports
import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { ApplicationConfig, provideBrowserGlobalErrorListeners } from '@angular/core';
import { provideRouter, withViewTransitions } from '@angular/router';
import { routes } from './app.routes';
import { authInterceptor } from './core/interceptors';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    // Page routing
    provideRouter(routes, withViewTransitions()),
    // HTTP calls go through the interceptor
    provideHttpClient(withInterceptors([authInterceptor])),
  ],
};
