import { InjectionToken } from '@angular/core';

/** Base URL of the REST API. Apps provide it from their environment file. */
export const API_BASE = new InjectionToken<string>('API_BASE', {
  providedIn: 'root',
  factory: () => '/api/v1',
});

/** Separate storage keys let the public site and the admin panel keep independent sessions. */
export const AUTH_STORAGE_KEY = new InjectionToken<string>('AUTH_STORAGE_KEY', {
  providedIn: 'root',
  factory: () => 'erkek.auth',
});
