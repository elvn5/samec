import { DatePipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import {
  ACCENTS,
  API_BASE,
  AuthService,
  DisplayTheme,
  Session,
  SocialApi,
  TelegramLink,
  ThemeService,
  apiError,
} from '@samec/shared';
import { MessageService } from 'primeng/api';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Password } from 'primeng/password';
import { describeUserAgent } from '../core/user-agent';
import { Avatar } from '../ui/avatar';
import { PageHeader } from '../ui/page-header';

interface SettingsLink {
  link: string;
  title: string;
  text: string;
  icon: string;
}

/** Settings frame: the list of sections on the left, the open section on the right. */
@Component({
  selector: 'app-settings',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, PageHeader],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="settings">
      <section class="settings-list">
        <app-page-header title="Settings" />
        @for (s of sections; track s.link) {
          <a class="settings-link" [routerLink]="s.link" routerLinkActive="active">
            <i [class]="s.icon"></i>
            <span class="grow">
              <b>{{ s.title }}</b>
              <span class="muted">{{ s.text }}</span>
            </span>
            <i class="pi pi-angle-right muted"></i>
          </a>
        }
      </section>
      <section class="settings-detail">
        <router-outlet />
      </section>
    </div>
  `,
})
export class SettingsPage {
  protected readonly sections: SettingsLink[] = [
    {
      link: 'account',
      title: 'Your account',
      text: 'Your username, email and account information.',
      icon: 'pi pi-user',
    },
    { link: 'password', title: 'Change your password', text: 'Change your password at any time.', icon: 'pi pi-key' },
    {
      link: 'devices',
      title: 'Security and account access',
      text: 'Devices and sessions that are signed in to your account.',
      icon: 'pi pi-lock',
    },
    {
      link: 'telegram',
      title: 'Notifications',
      text: 'Get account notifications in Telegram.',
      icon: 'pi pi-bell',
    },
    { link: 'display', title: 'Display', text: 'Colour theme and accent colour.', icon: 'pi pi-palette' },
  ];
}

// ---- sections ----

@Component({
  selector: 'app-settings-account',
  imports: [ReactiveFormsModule, DatePipe, PageHeader, Button, InputText],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Account information" />
    @if (auth.user(); as u) {
      <form class="settings-body stack" [formGroup]="form" (ngSubmit)="save()">
        <label
          >Username
          <span class="input-prefix"
            ><span class="muted">&#64;</span><input pInputText formControlName="username" maxlength="15"
          /></span>
        </label>
        <p class="hint muted">
          3–15 characters: letters, digits and underscores. Your profile is at /{{ form.value.username || u.username }}.
        </p>
        @if (msg()) {
          <p [class]="ok() ? 'success' : 'error'">{{ msg() }}</p>
        }
        <div class="row">
          <span class="spacer"></span><p-button type="submit" label="Save" [disabled]="form.invalid || form.pristine" />
        </div>
      </form>
      <dl class="settings-facts">
        <dt>Email</dt>
        <dd>
          {{ u.email }}
          @if (u.emailVerifiedAt) {
            <span class="badge">verified</span>
          } @else {
            <span class="badge">not verified</span>
            <button type="button" class="link-btn" (click)="resend()">Resend confirmation</button>
          }
        </dd>
        <dt>Account created</dt>
        <dd>{{ u.createdAt | date: 'medium' }}</dd>
        @if (u.role === 'admin') {
          <dt>Role</dt>
          <dd>Administrator</dd>
        }
      </dl>
    }
  `,
})
export class AccountSettings {
  protected readonly auth = inject(AuthService);
  private readonly api = inject(SocialApi);
  private readonly http = inject(HttpClient);
  private readonly base = inject(API_BASE);
  private readonly toast = inject(MessageService);
  protected readonly form = inject(FormBuilder).nonNullable.group({
    username: [this.auth.user()?.username ?? '', [Validators.required, Validators.pattern(/^[A-Za-z0-9_]{3,15}$/)]],
  });
  protected readonly msg = signal('');
  protected readonly ok = signal(false);

  protected save(): void {
    this.api.updateMe(this.form.getRawValue()).subscribe({
      next: (u) => {
        this.auth.setUser(u);
        this.form.markAsPristine();
        this.ok.set(true);
        this.msg.set('Saved');
      },
      error: (err) => {
        this.ok.set(false);
        this.msg.set(apiError(err));
      },
    });
  }

  protected resend(): void {
    this.http.post(`${this.base}/auth/resend-verification`, {}).subscribe({
      next: () => this.toast.add({ severity: 'info', summary: 'Confirmation email sent', life: 3000 }),
      error: (err) => this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 }),
    });
  }
}

@Component({
  selector: 'app-settings-password',
  imports: [ReactiveFormsModule, PageHeader, Button, Password],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Change your password" />
    <form class="settings-body stack" [formGroup]="form" (ngSubmit)="save()">
      <label for="current-password">Current password</label>
      <p-password
        inputId="current-password"
        formControlName="currentPassword"
        [feedback]="false"
        [toggleMask]="true"
        autocomplete="current-password"
        styleClass="w-full"
        inputStyleClass="w-full"
      />
      <label for="new-password">New password (at least 8 characters)</label>
      <p-password
        inputId="new-password"
        formControlName="newPassword"
        [feedback]="false"
        [toggleMask]="true"
        autocomplete="new-password"
        styleClass="w-full"
        inputStyleClass="w-full"
      />
      <p class="hint muted">Changing your password will sign you out of all your other devices.</p>
      @if (msg()) {
        <p [class]="ok() ? 'success' : 'error'">{{ msg() }}</p>
      }
      <div class="row">
        <span class="spacer"></span><p-button type="submit" label="Save" [disabled]="form.invalid" />
      </div>
    </form>
  `,
})
export class PasswordSettings {
  private readonly http = inject(HttpClient);
  private readonly base = inject(API_BASE);
  protected readonly form = inject(FormBuilder).nonNullable.group({
    currentPassword: ['', Validators.required],
    newPassword: ['', [Validators.required, Validators.minLength(8)]],
  });
  protected readonly msg = signal('');
  protected readonly ok = signal(false);

  protected save(): void {
    this.http.post(`${this.base}/me/password`, this.form.getRawValue()).subscribe({
      next: () => {
        this.ok.set(true);
        this.msg.set('Password changed. Other devices were signed out.');
        this.form.reset();
      },
      error: (err) => {
        this.ok.set(false);
        this.msg.set(apiError(err));
      },
    });
  }
}

@Component({
  selector: 'app-settings-devices',
  imports: [DatePipe, PageHeader],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Sessions" subtitle="Devices signed in to your account" />
    @if (error()) {
      <p class="settings-body error">{{ error() }}</p>
    }
    @for (s of sessions(); track s.id) {
      <div class="session">
        <i class="pi" [class.pi-mobile]="isMobile(s.userAgent)" [class.pi-desktop]="!isMobile(s.userAgent)"></i>
        <div class="grow">
          <b>{{ device(s.userAgent) }}</b>
          @if (s.current) {
            <span class="badge">this device</span>
          }
          <div class="muted">
            {{ s.ip || 'unknown IP' }} · signed in {{ s.createdAt | date: 'mediumDate' }} · active
            {{ s.lastUsedAt | date: 'short' }}
          </div>
        </div>
        @if (!s.current) {
          <button type="button" class="pill-btn pill-outline" (click)="revoke(s)">Sign out</button>
        }
      </div>
    }
    @if (sessions().length > 1) {
      <div class="settings-body">
        <button type="button" class="pill-btn pill-danger-text" (click)="revokeOthers()">
          Sign out of all other sessions
        </button>
      </div>
    }
  `,
})
export class DevicesSettings {
  private readonly auth = inject(AuthService);
  protected readonly sessions = signal<Session[]>([]);
  protected readonly error = signal('');

  constructor() {
    this.auth.sessions().subscribe({
      next: (s) => this.sessions.set(s),
      error: (e) => this.error.set(apiError(e)),
    });
  }

  protected device = describeUserAgent;

  protected isMobile(ua: string): boolean {
    return /Android|iPhone|iPad|samec-mobile/i.test(ua);
  }

  protected revoke(s: Session): void {
    this.auth.revokeSession(s.id).subscribe({
      next: () => this.sessions.update((all) => all.filter((x) => x.id !== s.id)),
      error: (e) => this.error.set(apiError(e)),
    });
  }

  protected revokeOthers(): void {
    this.auth.revokeOtherSessions().subscribe({
      next: () => this.sessions.update((all) => all.filter((x) => x.current)),
      error: (e) => this.error.set(apiError(e)),
    });
  }
}

@Component({
  selector: 'app-settings-telegram',
  imports: [PageHeader, Button],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Notifications" subtitle="Telegram" />
    <div class="settings-body stack">
      @if (auth.user()?.telegramChatId) {
        <p>
          Telegram is linked{{ auth.user()?.telegramUsername ? ' as @' + auth.user()?.telegramUsername : '' }}. Account
          alerts (like password changes) are sent there.
        </p>
        <div class="row"><p-button label="Unlink" severity="secondary" [outlined]="true" (onClick)="unlink()" /></div>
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
        <div class="row"><p-button label="I’ve linked it" (onClick)="refresh()" /></div>
      } @else {
        <p class="muted">Get account alerts in Telegram.</p>
        <div class="row"><p-button label="Link Telegram" (onClick)="start()" /></div>
      }
    </div>
  `,
})
export class TelegramSettings {
  protected readonly auth = inject(AuthService);
  private readonly http = inject(HttpClient);
  private readonly base = inject(API_BASE);
  protected readonly link = signal<TelegramLink | null>(null);

  protected start(): void {
    this.http.post<TelegramLink>(`${this.base}/me/telegram`, {}).subscribe((l) => this.link.set(l));
  }

  protected unlink(): void {
    this.http.delete(`${this.base}/me/telegram`).subscribe(() => this.refresh());
  }

  protected refresh(): void {
    this.auth.refreshUser().subscribe(() => this.link.set(null));
  }
}

@Component({
  selector: 'app-settings-display',
  imports: [FormsModule, PageHeader, Avatar],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Display" />
    <div class="settings-body stack">
      <p class="muted">
        Manage your colour and background. These settings affect all the Samec accounts on this browser.
      </p>
      <div class="display-preview">
        <app-avatar [user]="sample" [link]="false" />
        <div>
          <div><b>Samec</b> <span class="muted">&#64;samec · 1h</span></div>
          <p>
            At the heart of Samec are short messages called posts — just like this one — which can include
            <span class="accent">#hashtags</span> and <span class="accent">&#64;mentions</span>.
          </p>
        </div>
      </div>

      <h3 class="settings-h">Colour</h3>
      <div class="accent-picker" role="radiogroup" aria-label="Accent colour">
        @for (a of accents; track a.id) {
          <button
            type="button"
            role="radio"
            class="accent-swatch"
            [style.background]="a.color"
            [attr.aria-checked]="theme.accent() === a.id"
            [attr.aria-label]="a.id"
            (click)="theme.accent.set(a.id)"
          >
            @if (theme.accent() === a.id) {
              <i class="pi pi-check"></i>
            }
          </button>
        }
      </div>

      <h3 class="settings-h">Background</h3>
      <div class="bg-picker" role="radiogroup" aria-label="Background">
        @for (b of backgrounds; track b.id) {
          <label class="bg-option" [class]="'bg-option bg-' + b.id" [class.active]="theme.theme() === b.id">
            <input type="radio" name="bg" [value]="b.id" [ngModel]="theme.theme()" (ngModelChange)="pick($event)" />
            <span>{{ b.label }}</span>
          </label>
        }
      </div>
    </div>
  `,
})
export class DisplaySettings {
  protected readonly theme = inject(ThemeService);
  protected readonly accents = ACCENTS;
  protected readonly backgrounds: { id: DisplayTheme; label: string }[] = [
    { id: 'light', label: 'Default' },
    { id: 'dim', label: 'Dim' },
    { id: 'dark', label: 'Lights out' },
  ];
  protected readonly sample = { id: 'samec', username: 'samec', name: 'Samec' };
  protected readonly current = computed(() => this.theme.theme());

  protected pick(t: DisplayTheme): void {
    this.theme.theme.set(t);
  }
}
