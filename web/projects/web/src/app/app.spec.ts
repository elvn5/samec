import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { HttpClient } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { AuthResponse, AuthService, authInterceptor } from '@samec/shared';
import { App } from './app';

const response: AuthResponse = {
  token: 'jwt-token',
  expiresAt: new Date(Date.now() + 3600_000).toISOString(),
  user: {
    id: '1',
    email: 'a@b.c',
    name: 'Alice',
    role: 'user',
    emailVerifiedAt: null,
    telegramChatId: null,
    telegramUsername: null,
    createdAt: '',
    updatedAt: '',
  },
};

describe('web app', () => {
  beforeEach(() => {
    localStorage.clear();
    TestBed.configureTestingModule({
      providers: [
        provideRouter([{ path: 'login', children: [] }]),
        provideHttpClient(withInterceptors([authInterceptor])),
        provideHttpClientTesting(),
      ],
    });
  });

  it('shows sign-in links for guests', async () => {
    const fixture = TestBed.createComponent(App);
    await fixture.whenStable();
    expect(fixture.nativeElement.textContent).toContain('Sign in');
  });

  it('stores the session on login and sends the bearer token', () => {
    const auth = TestBed.inject(AuthService);
    const http = TestBed.inject(HttpClient);
    const ctrl = TestBed.inject(HttpTestingController);

    auth.login('a@b.c', 'password1').subscribe();
    ctrl.expectOne('/api/v1/auth/login').flush(response);

    expect(auth.isLoggedIn()).toBe(true);
    expect(auth.user()?.name).toBe('Alice');
    expect(localStorage.getItem('samec.auth')).toContain('jwt-token');

    http.get('/api/v1/me').subscribe();
    const req = ctrl.expectOne('/api/v1/me');
    expect(req.request.headers.get('Authorization')).toBe('Bearer jwt-token');
    req.flush(response.user);
    ctrl.verify();
  });

  it('logs out on 401', () => {
    const auth = TestBed.inject(AuthService);
    const http = TestBed.inject(HttpClient);
    const ctrl = TestBed.inject(HttpTestingController);

    auth.login('a@b.c', 'password1').subscribe();
    ctrl.expectOne('/api/v1/auth/login').flush(response);

    http.get('/api/v1/notes').subscribe({ error: () => undefined });
    ctrl.expectOne('/api/v1/notes').flush({ error: 'expired' }, { status: 401, statusText: 'Unauthorized' });
    expect(auth.isLoggedIn()).toBe(false);
  });
});
