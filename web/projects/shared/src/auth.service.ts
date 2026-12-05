import { HttpClient, HttpContext, HttpContextToken, HttpErrorResponse } from '@angular/common/http';
import { Injectable, computed, inject, signal } from '@angular/core';
import { Observable, firstValueFrom, from, map, of, switchMap, tap } from 'rxjs';
import { API_BASE, AUTH_STORAGE_KEY } from './config';
import { AuthResponse, Session, User } from './models';

/** Requests flagged with this are sent as-is: no bearer token, no refresh on 401. */
export const SKIP_AUTH = new HttpContextToken<boolean>(() => false);

/** Access tokens this close to expiry are refreshed before use. */
const EXPIRY_SKEW_MS = 30_000;

type StoredSession = Omit<AuthResponse, 'user'> & { user: User };

/**
 * Holds the token pair in localStorage. Access tokens are short-lived; the refresh token
 * rotates on every use and the API revokes the whole session when an old one is replayed,
 * so refreshes are serialised across tabs (Web Locks) and tabs pick up each other's tokens.
 */
@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly key = inject(AUTH_STORAGE_KEY);
  private readonly base = inject(API_BASE);
  private readonly session = signal<StoredSession | null>(this.load());
  private inflight: Promise<string> | null = null;

  readonly user = computed(() => this.session()?.user ?? null);
  readonly token = computed(() => this.session()?.accessToken ?? null);
  readonly isLoggedIn = computed(() => this.session() !== null);
  readonly isAdmin = computed(() => this.user()?.role === 'admin');

  constructor() {
    if (typeof window !== 'undefined') {
      window.addEventListener('storage', (e) => {
        if (e.key === this.key) this.session.set(this.load());
      });
    }
  }

  login(email: string, password: string): Observable<AuthResponse> {
    return this.http
      .post<AuthResponse>(`${this.base}/auth/login`, { email, password }, { context: skipAuth() })
      .pipe(tap((r) => this.persist(r)));
  }

  register(email: string, password: string, name: string): Observable<AuthResponse> {
    return this.http
      .post<AuthResponse>(`${this.base}/auth/register`, { email, password, name }, { context: skipAuth() })
      .pipe(tap((r) => this.persist(r)));
  }

  refreshUser(): Observable<User> {
    return this.http.get<User>(`${this.base}/me`).pipe(tap((u) => this.setUser(u)));
  }

  setUser(user: User): void {
    const s = this.session();
    if (s) this.persist({ ...s, user });
  }

  /** True when the access token can be sent without refreshing first. */
  accessTokenFresh(): boolean {
    const s = this.session();
    return !!s && new Date(s.accessTokenExpiresAt).getTime() - EXPIRY_SKEW_MS > Date.now();
  }

  /**
   * Returns a usable access token, refreshing at most once at a time. Clears the session on 401.
   * force skips the client-side expiry check (the server rejected a token we thought was fresh).
   */
  refresh(force = false): Observable<string> {
    this.inflight ??= withLock(`${this.key}.refresh`, () => this.doRefresh(force)).finally(
      () => (this.inflight = null),
    );
    return from(this.inflight);
  }

  /** Signs out locally at once and revokes the session on the server in the background. */
  logout(): void {
    const s = this.session();
    this.clear();
    if (!s) return;
    const token$ = this.isFresh(s)
      ? of(s.accessToken)
      : this.http
          .post<AuthResponse>(`${this.base}/auth/refresh`, { refreshToken: s.refreshToken }, { context: skipAuth() })
          .pipe(map((r) => r.accessToken));
    token$
      .pipe(
        switchMap((token) =>
          this.http.post<void>(`${this.base}/auth/logout`, null, {
            context: skipAuth(),
            headers: { Authorization: `Bearer ${token}` },
          }),
        ),
      )
      .subscribe({ error: () => undefined });
  }

  /** Forgets the session locally (the server side is already gone). */
  clear(): void {
    localStorage.removeItem(this.key);
    this.session.set(null);
  }

  sessions(): Observable<Session[]> {
    return this.http.get<Session[]>(`${this.base}/me/sessions`);
  }

  revokeSession(id: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/me/sessions/${encodeURIComponent(id)}`);
  }

  revokeOtherSessions(): Observable<void> {
    return this.http.delete<void>(`${this.base}/me/sessions`);
  }

  private async doRefresh(force: boolean): Promise<string> {
    const mine = this.session()?.refreshToken;
    const stored = this.load();
    if (!stored) {
      this.session.set(null);
      throw new Error('signed out');
    }
    // Another tab already rotated the pair: adopt its tokens instead of replaying ours.
    if (stored.refreshToken !== mine) {
      this.session.set(stored);
      return stored.accessToken;
    }
    if (!force && this.isFresh(stored)) return stored.accessToken;
    try {
      const r = await firstValueFrom(
        this.http.post<AuthResponse>(
          `${this.base}/auth/refresh`,
          { refreshToken: stored.refreshToken },
          { context: skipAuth() },
        ),
      );
      this.persist(r);
      return r.accessToken;
    } catch (err) {
      if (err instanceof HttpErrorResponse && (err.status === 401 || err.status === 400)) this.clear();
      throw err;
    }
  }

  private isFresh(s: StoredSession): boolean {
    return new Date(s.accessTokenExpiresAt).getTime() - EXPIRY_SKEW_MS > Date.now();
  }

  private persist(r: StoredSession): void {
    const s: StoredSession = {
      accessToken: r.accessToken,
      accessTokenExpiresAt: r.accessTokenExpiresAt,
      refreshToken: r.refreshToken,
      refreshTokenExpiresAt: r.refreshTokenExpiresAt,
      user: r.user,
    };
    localStorage.setItem(this.key, JSON.stringify(s));
    this.session.set(s);
  }

  private load(): StoredSession | null {
    try {
      const raw = localStorage.getItem(this.key);
      if (!raw) return null;
      const s = JSON.parse(raw) as Partial<StoredSession>;
      // Also drops sessions saved by the old single-token format.
      if (!s.refreshToken || !s.user || new Date(s.refreshTokenExpiresAt ?? 0).getTime() <= Date.now()) {
        localStorage.removeItem(this.key);
        return null;
      }
      return s as StoredSession;
    } catch {
      return null;
    }
  }
}

function skipAuth(): HttpContext {
  return new HttpContext().set(SKIP_AUTH, true);
}

/** Runs fn under a cross-tab lock where the Web Locks API exists (not in jsdom / old browsers). */
function withLock<T>(name: string, fn: () => Promise<T>): Promise<T> {
  const locks = typeof navigator !== 'undefined' ? navigator.locks : undefined;
  return locks ? (locks.request(name, fn) as Promise<T>) : fn();
}
