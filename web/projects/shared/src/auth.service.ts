import { HttpClient } from '@angular/common/http';
import { Injectable, InjectionToken, computed, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { AuthResponse, User } from './models';

/** Separate storage keys let the public site and the admin panel keep independent sessions. */
export const AUTH_STORAGE_KEY = new InjectionToken<string>('AUTH_STORAGE_KEY', {
  providedIn: 'root',
  factory: () => 'samec.auth',
});

export const API_BASE = '/api/v1';

interface StoredSession {
  token: string;
  expiresAt: string;
  user: User;
}

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly key = inject(AUTH_STORAGE_KEY);
  private readonly session = signal<StoredSession | null>(this.load());

  readonly user = computed(() => this.session()?.user ?? null);
  readonly token = computed(() => this.session()?.token ?? null);
  readonly isLoggedIn = computed(() => this.session() !== null);
  readonly isAdmin = computed(() => this.user()?.role === 'admin');

  login(email: string, password: string): Observable<AuthResponse> {
    return this.http
      .post<AuthResponse>(`${API_BASE}/auth/login`, { email, password })
      .pipe(tap((r) => this.store(r)));
  }

  register(email: string, password: string, name: string): Observable<AuthResponse> {
    return this.http
      .post<AuthResponse>(`${API_BASE}/auth/register`, { email, password, name })
      .pipe(tap((r) => this.store(r)));
  }

  refreshUser(): Observable<User> {
    return this.http.get<User>(`${API_BASE}/me`).pipe(tap((u) => this.setUser(u)));
  }

  setUser(user: User): void {
    const s = this.session();
    if (s) this.persist({ ...s, user });
  }

  logout(): void {
    localStorage.removeItem(this.key);
    this.session.set(null);
  }

  private store(r: AuthResponse): void {
    this.persist({ token: r.token, expiresAt: r.expiresAt, user: r.user });
  }

  private persist(s: StoredSession): void {
    localStorage.setItem(this.key, JSON.stringify(s));
    this.session.set(s);
  }

  private load(): StoredSession | null {
    try {
      const raw = localStorage.getItem(this.key);
      if (!raw) return null;
      const s = JSON.parse(raw) as StoredSession;
      if (!s.token || new Date(s.expiresAt).getTime() <= Date.now()) {
        localStorage.removeItem(this.key);
        return null;
      }
      return s;
    } catch {
      return null;
    }
  }
}
