import { HttpErrorResponse, HttpInterceptorFn, HttpRequest } from '@angular/common/http';
import { inject } from '@angular/core';
import { Router } from '@angular/router';
import { catchError, of, switchMap, throwError } from 'rxjs';
import { AuthService, SKIP_AUTH } from './auth.service';
import { API_BASE } from './config';

/**
 * Adds the bearer token to API calls. Expired access tokens are refreshed before the request;
 * a 401 triggers one refresh + retry, and only if that fails the user is sent to /login.
 */
export const authInterceptor: HttpInterceptorFn = (req, next) => {
  const auth = inject(AuthService);
  const router = inject(Router);
  const base = inject(API_BASE);

  if (!req.url.startsWith(base) || req.context.get(SKIP_AUTH) || !auth.isLoggedIn()) {
    return next(req);
  }

  const withToken = (r: HttpRequest<unknown>, token: string) =>
    r.clone({ setHeaders: { Authorization: `Bearer ${token}` } });
  let used = '';

  const token$ = auth.accessTokenFresh() ? of(auth.token() ?? '') : auth.refresh();
  return token$.pipe(
    switchMap((token) => next(withToken(req, (used = token)))),
    catchError((err: unknown) => {
      if (!is401(err) || !auth.isLoggedIn()) return throwError(() => err);
      // A parallel request may already have refreshed: reuse its token, else refresh now.
      const current = auth.token();
      const retry$ = current && current !== used ? of(current) : auth.refresh(true);
      return retry$.pipe(switchMap((token) => next(withToken(req, token))));
    }),
    catchError((err: unknown) => {
      if (is401(err) || !auth.isLoggedIn()) {
        auth.clear();
        router.navigate(['/login'], { queryParams: { returnUrl: router.url } });
      }
      return throwError(() => err);
    }),
  );
};

function is401(err: unknown): boolean {
  return err instanceof HttpErrorResponse && err.status === 401;
}

/** Extracts the API's {"error": "..."} message. */
export function apiError(err: unknown, fallback = 'Something went wrong'): string {
  if (err instanceof HttpErrorResponse) {
    if (err.status === 0) return 'Network error: the server is unreachable';
    const msg = (err.error as { error?: string } | null)?.error;
    if (msg) return msg;
  }
  return fallback;
}
