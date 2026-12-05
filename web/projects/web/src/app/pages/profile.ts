import { HttpClient } from '@angular/common/http';
import { DatePipe } from '@angular/common';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { API_BASE, AuthService, Session, TelegramLink, User, apiError } from '@samec/shared';

@Component({
  selector: 'app-profile',
  imports: [ReactiveFormsModule, DatePipe],
  template: `
    <div class="stack">
      <form class="card stack" [formGroup]="profile" (ngSubmit)="saveProfile()">
        <h2>Profile</h2>
        <p class="muted">{{ auth.user()?.email }}</p>
        <label>Name <input formControlName="name" /></label>
        @if (profileMsg()) {
          <p class="success">{{ profileMsg() }}</p>
        }
        <div class="row"><button type="submit">Save</button></div>
      </form>

      <form class="card stack" [formGroup]="password" (ngSubmit)="changePassword()">
        <h2>Password</h2>
        <label
          >Current password <input type="password" formControlName="currentPassword" autocomplete="current-password"
        /></label>
        <label>New password <input type="password" formControlName="newPassword" autocomplete="new-password" /></label>
        <p class="muted">Other devices will be signed out.</p>
        @if (passwordMsg()) {
          <p [class]="passwordOk() ? 'success' : 'error'">{{ passwordMsg() }}</p>
        }
        <div class="row"><button type="submit" [disabled]="password.invalid">Change password</button></div>
      </form>

      <section class="card stack">
        <h2>Devices</h2>
        @if (sessionsError()) {
          <p class="error">{{ sessionsError() }}</p>
        }
        <ul class="sessions">
          @for (s of sessions(); track s.id) {
            <li class="row">
              <div class="grow">
                <b>{{ deviceName(s.userAgent) }}</b>
                @if (s.current) {
                  <span class="badge">this device</span>
                }
                <div class="muted">
                  {{ s.ip || 'unknown IP' }} · signed in {{ s.createdAt | date: 'medium' }} · active
                  {{ s.lastUsedAt | date: 'medium' }}
                </div>
              </div>
              @if (!s.current) {
                <button class="secondary" (click)="revokeSession(s)">Sign out</button>
              }
            </li>
          }
        </ul>
        @if (sessions().length > 1) {
          <div class="row"><button class="secondary" (click)="revokeOthers()">Sign out all other devices</button></div>
        }
      </section>

      <section class="card stack">
        <h2>Telegram</h2>
        @if (auth.user()?.telegramChatId) {
          <p>Linked{{ auth.user()?.telegramUsername ? ' as @' + auth.user()?.telegramUsername : '' }}.</p>
          <div class="row"><button class="secondary" (click)="unlinkTelegram()">Unlink</button></div>
        } @else if (link(); as l) {
          @if (l.url) {
            <p>
              Open the bot and press <b>Start</b>: <a [href]="l.url" target="_blank" rel="noopener">{{ l.url }}</a>
            </p>
          } @else {
            <p>
              Send <code>/start {{ l.code }}</code> to the bot.
            </p>
          }
          <p class="muted">The code expires in {{ l.expiresIn / 60 }} minutes.</p>
          <div class="row"><button class="secondary" (click)="refresh()">I've linked it</button></div>
        } @else {
          <p class="muted">Get notifications and account info in Telegram.</p>
          <div class="row"><button (click)="linkTelegram()">Link Telegram</button></div>
        }
      </section>
    </div>
  `,
})
export class ProfilePage {
  protected readonly auth = inject(AuthService);
  private readonly http = inject(HttpClient);
  private readonly api = inject(API_BASE);
  private readonly fb = inject(FormBuilder).nonNullable;

  readonly profile = this.fb.group({ name: [this.auth.user()?.name ?? '', Validators.maxLength(100)] });
  readonly password = this.fb.group({
    currentPassword: ['', Validators.required],
    newPassword: ['', [Validators.required, Validators.minLength(8)]],
  });
  readonly profileMsg = signal('');
  readonly passwordMsg = signal('');
  readonly passwordOk = signal(false);
  readonly link = signal<TelegramLink | null>(null);
  readonly sessions = signal<Session[]>([]);
  readonly sessionsError = signal('');

  constructor() {
    this.loadSessions();
  }

  loadSessions(): void {
    this.auth.sessions().subscribe({
      next: (s) => {
        this.sessions.set(s);
        this.sessionsError.set('');
      },
      error: (e) => this.sessionsError.set(apiError(e)),
    });
  }

  revokeSession(s: Session): void {
    this.auth.revokeSession(s.id).subscribe({
      next: () => this.sessions.update((all) => all.filter((x) => x.id !== s.id)),
      error: (e) => this.sessionsError.set(apiError(e)),
    });
  }

  revokeOthers(): void {
    this.auth.revokeOtherSessions().subscribe({
      next: () => this.sessions.update((all) => all.filter((x) => x.current)),
      error: (e) => this.sessionsError.set(apiError(e)),
    });
  }

  /** Short human label for a User-Agent string. */
  deviceName(ua: string): string {
    return describeUserAgent(ua);
  }

  saveProfile(): void {
    this.http.patch<User>(`${this.api}/me`, this.profile.getRawValue()).subscribe((u) => {
      this.auth.setUser(u);
      this.profileMsg.set('Saved');
    });
  }

  changePassword(): void {
    this.http.post(`${this.api}/me/password`, this.password.getRawValue()).subscribe({
      next: () => {
        this.passwordOk.set(true);
        this.passwordMsg.set('Password changed');
        this.password.reset();
        this.loadSessions();
      },
      error: (e) => {
        this.passwordOk.set(false);
        this.passwordMsg.set(apiError(e));
      },
    });
  }

  linkTelegram(): void {
    this.http.post<TelegramLink>(`${this.api}/me/telegram`, {}).subscribe((l) => this.link.set(l));
  }

  unlinkTelegram(): void {
    this.http.delete(`${this.api}/me/telegram`).subscribe(() => this.refresh());
  }

  refresh(): void {
    this.auth.refreshUser().subscribe(() => this.link.set(null));
  }
}

export function describeUserAgent(ua: string): string {
  if (!ua) return 'Unknown device';
  const app = /samec-mobile\/\S+\s*\(([^)]*)\)/.exec(ua);
  if (app) {
    const details = app[1]
      .split(';')
      .map((p) => p.trim())
      .filter(Boolean)
      .reverse()
      .join(', ');
    return details ? `Samec app · ${details}` : 'Samec app';
  }
  if (/samec-mobile|ktor/i.test(ua)) return 'Samec app';
  const browser = /Edg\//.test(ua)
    ? 'Edge'
    : /OPR\//.test(ua)
      ? 'Opera'
      : /Firefox\//.test(ua)
        ? 'Firefox'
        : /Chrome\//.test(ua)
          ? 'Chrome'
          : /Safari\//.test(ua)
            ? 'Safari'
            : '';
  const os = /Android/.test(ua)
    ? 'Android'
    : /iPhone|iPad|iOS/.test(ua)
      ? 'iOS'
      : /Windows/.test(ua)
        ? 'Windows'
        : /Mac OS X|Macintosh/.test(ua)
          ? 'macOS'
          : /Linux/.test(ua)
            ? 'Linux'
            : '';
  if (browser && os) return `${browser} on ${os}`;
  return browser || os || ua.slice(0, 60);
}
