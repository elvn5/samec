// Production build settings. `ng serve` swaps in environment.development.ts (see angular.json).
export const environment = {
  production: true,
  /** Same origin: Caddy routes /api/* to the API service. */
  apiBase: '/api/v1',
};
