import { HttpClient, provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { AuthResponse, AuthService, authInterceptor } from '@erkek/shared';
import { describeUserAgent } from './core/user-agent';
import { relativeTime, segments } from './core/format';
import { AuthLayout } from './layout/auth-layout';

const inMs = (ms: number) => new Date(Date.now() + ms).toISOString();

function authResponse(access: string, refresh: string, accessTtlMs = 15 * 60_000): AuthResponse {
  return {
    accessToken: access,
    accessTokenExpiresAt: inMs(accessTtlMs),
    refreshToken: refresh,
    refreshTokenExpiresAt: inMs(30 * 24 * 3600_000),
    user: {
      id: '1',
      email: 'a@b.c',
      name: 'Alice',
      username: 'alice',
      bio: '',
      location: '',
      website: '',
      role: 'user',
      emailVerifiedAt: null,
      telegramChatId: null,
      telegramUsername: null,
      createdAt: '',
      updatedAt: '',
    },
  };
}

/** Lets promise-based refresh logic settle between HTTP expectations. */
const tick = () => new Promise((r) => setTimeout(r));

describe('web app', () => {
  let auth: AuthService;
  let http: HttpClient;
  let ctrl: HttpTestingController;

  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([{ path: 'login', children: [] }]),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    });
    auth = TestBed.inject(AuthService);
    http = TestBed.inject(HttpClient);
    ctrl = TestBed.inject(HttpTestingController);
  });

  afterEach(() => ctrl.verify());

  function login(r = authResponse('access-1', 'refresh-1')): void {
    auth.login('a@b.c', 'password1').subscribe();
    const req = ctrl.expectOne('/api/v1/auth/login');
    expect(req.request.headers.has('Authorization')).toBe(false);
    req.flush(r);
  }

  it('shows sign-in links for guests', async () => {
    const fixture = TestBed.createComponent(AuthLayout);
    await fixture.whenStable();
    expect(fixture.nativeElement.textContent).toContain('Sign in');
  });

  it('stores the session on login and sends the bearer token', () => {
    login();
    expect(auth.isLoggedIn()).toBe(true);
    expect(auth.user()?.name).toBe('Alice');
    expect(localStorage.getItem('erkek.auth')).toContain('refresh-1');

    http.get('/api/v1/me').subscribe();
    const req = ctrl.expectOne('/api/v1/me');
    expect(req.request.headers.get('Authorization')).toBe('Bearer access-1');
    req.flush({});
  });

  it('refreshes once on 401 and retries the queued requests', async () => {
    login();
    const results: unknown[] = [];
    http.get('/api/v1/notes').subscribe((r) => results.push(r));
    http.get('/api/v1/me').subscribe((r) => results.push(r));
    ctrl.expectOne('/api/v1/notes').flush({ error: 'expired' }, { status: 401, statusText: 'Unauthorized' });
    ctrl.expectOne('/api/v1/me').flush({ error: 'expired' }, { status: 401, statusText: 'Unauthorized' });
    await tick();

    const refresh = ctrl.expectOne('/api/v1/auth/refresh'); // single flight
    expect(refresh.request.body).toEqual({ refreshToken: 'refresh-1' });
    refresh.flush(authResponse('access-2', 'refresh-2'));
    await tick();

    for (const url of ['/api/v1/notes', '/api/v1/me']) {
      const retry = ctrl.expectOne(url);
      expect(retry.request.headers.get('Authorization')).toBe('Bearer access-2');
      retry.flush({ ok: url });
    }
    expect(results).toHaveLength(2);
    expect(localStorage.getItem('erkek.auth')).toContain('refresh-2');
  });

  it('refreshes an expired access token before sending', async () => {
    login(authResponse('old', 'refresh-1', -1000));
    http.get('/api/v1/me').subscribe();
    await tick();
    ctrl.expectOne('/api/v1/auth/refresh').flush(authResponse('new', 'refresh-2'));
    await tick();
    expect(ctrl.expectOne('/api/v1/me').request.headers.get('Authorization')).toBe('Bearer new');
  });

  it('signs out when the refresh token is rejected', async () => {
    login();
    let failed = false;
    http.get('/api/v1/notes').subscribe({ error: () => (failed = true) });
    ctrl.expectOne('/api/v1/notes').flush({ error: 'revoked' }, { status: 401, statusText: 'Unauthorized' });
    await tick();
    ctrl.expectOne('/api/v1/auth/refresh').flush({ error: 'reused' }, { status: 401, statusText: 'Unauthorized' });
    await tick();
    expect(failed).toBe(true);
    expect(auth.isLoggedIn()).toBe(false);
    expect(localStorage.getItem('erkek.auth')).toBeNull();
  });

  it('revokes the session on logout', () => {
    login();
    auth.logout();
    expect(auth.isLoggedIn()).toBe(false);
    const req = ctrl.expectOne('/api/v1/auth/logout');
    expect(req.request.headers.get('Authorization')).toBe('Bearer access-1');
    req.flush(null, { status: 204, statusText: 'No Content' });
  });

  it('splits post text into mentions, hashtags and links', () => {
    expect(segments('hi @bob, see #Erkek https://example.com/x.')).toEqual([
      { kind: 'text', text: 'hi ' },
      { kind: 'mention', text: '@bob', username: 'bob' },
      { kind: 'text', text: ', see ' },
      { kind: 'tag', text: '#Erkek' },
      { kind: 'text', text: ' ' },
      { kind: 'url', text: 'example.com/x', href: 'https://example.com/x' },
      { kind: 'text', text: '.' },
    ]);
    expect(segments('mail a@b.com')).toEqual([{ kind: 'text', text: 'mail a@b.com' }]);
  });

  it('formats timeline times', () => {
    const now = new Date('2026-12-06T12:00:00Z').getTime();
    expect(relativeTime('2026-12-06T11:59:58Z', now)).toBe('now');
    expect(relativeTime('2026-12-06T11:15:00Z', now)).toBe('45m');
    expect(relativeTime('2026-12-06T09:00:00Z', now)).toBe('3h');
    expect(relativeTime('2025-03-01T12:00:00Z', now)).toBe('Mar 1, 2025');
  });

  it('labels devices from the user agent', () => {
    expect(describeUserAgent('Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/131.0 Safari/537.36')).toBe(
      'Chrome on Windows',
    );
    expect(describeUserAgent('Mozilla/5.0 (iPhone; CPU iPhone OS 18_0) AppleWebKit Version/18.0 Safari/604.1')).toBe(
      'Safari on iOS',
    );
    expect(describeUserAgent('erkek-mobile/1.2.0 (Android 15; Google Pixel 7)')).toBe(
      'Erkek app · Google Pixel 7, Android 15',
    );
    expect(describeUserAgent('erkek-mobile/1.0')).toBe('Erkek app');
    expect(describeUserAgent('')).toBe('Unknown device');
  });
});
