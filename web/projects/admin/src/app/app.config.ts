import { provideHttpClient, withFetch, withInterceptors } from '@angular/common/http';
import { ApplicationConfig, provideBrowserGlobalErrorListeners, provideZonelessChangeDetection } from '@angular/core';
import { provideRouter, withComponentInputBinding } from '@angular/router';
import { API_BASE, AUTH_STORAGE_KEY, authInterceptor, provideErkekTheme } from '@erkek/shared';
import { environment } from '../environments/environment';
import { routes } from './app.routes';

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideZonelessChangeDetection(),
    provideRouter(routes, withComponentInputBinding()),
    provideHttpClient(withFetch(), withInterceptors([authInterceptor])),
    { provide: API_BASE, useValue: environment.apiBase },
    { provide: AUTH_STORAGE_KEY, useValue: 'erkek.admin.auth' },
    provideErkekTheme(),
  ],
};
