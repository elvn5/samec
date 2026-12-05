import { HttpClient } from '@angular/common/http';
import { Component, OnInit, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router, RouterLink } from '@angular/router';
import { API_BASE, AuthService, apiError } from '@samec/shared';

@Component({
  selector: 'app-login',
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <form class="card auth-card stack" [formGroup]="form" (ngSubmit)="submit()">
      <h2>Sign in</h2>
      <label>Email <input type="email" formControlName="email" autocomplete="email" /></label>
      <label>Password <input type="password" formControlName="password" autocomplete="current-password" /></label>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
      <button type="submit" [disabled]="form.invalid || busy()">Sign in</button>
      <div class="row">
        <a routerLink="/register">Create account</a>
        <span class="spacer"></span>
        <a routerLink="/forgot-password">Forgot password?</a>
      </div>
    </form>
  `,
})
export class LoginPage {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  readonly returnUrl = input<string>('/');
  readonly busy = signal(false);
  readonly error = signal('');
  readonly form = inject(FormBuilder).nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', Validators.required],
  });

  submit(): void {
    const { email, password } = this.form.getRawValue();
    this.busy.set(true);
    this.error.set('');
    this.auth.login(email, password).subscribe({
      next: () => this.router.navigateByUrl(this.returnUrl() || '/'),
      error: (e) => {
        this.error.set(apiError(e));
        this.busy.set(false);
      },
    });
  }
}

@Component({
  selector: 'app-register',
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <form class="card auth-card stack" [formGroup]="form" (ngSubmit)="submit()">
      <h2>Create account</h2>
      <label>Name <input formControlName="name" autocomplete="name" /></label>
      <label>Email <input type="email" formControlName="email" autocomplete="email" /></label>
      <label
        >Password (min. 8 characters)
        <input type="password" formControlName="password" autocomplete="new-password" />
      </label>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
      <button type="submit" [disabled]="form.invalid || busy()">Sign up</button>
      <a routerLink="/login">I already have an account</a>
    </form>
  `,
})
export class RegisterPage {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);
  readonly busy = signal(false);
  readonly error = signal('');
  readonly form = inject(FormBuilder).nonNullable.group({
    name: ['', Validators.maxLength(100)],
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(8)]],
  });

  submit(): void {
    const { email, password, name } = this.form.getRawValue();
    this.busy.set(true);
    this.error.set('');
    this.auth.register(email, password, name).subscribe({
      next: () => this.router.navigateByUrl('/'),
      error: (e) => {
        this.error.set(apiError(e));
        this.busy.set(false);
      },
    });
  }
}

@Component({
  selector: 'app-forgot-password',
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <form class="card auth-card stack" [formGroup]="form" (ngSubmit)="submit()">
      <h2>Forgot password</h2>
      @if (sent()) {
        <p class="success">If this email is registered, a reset link is on its way.</p>
      } @else {
        <label>Email <input type="email" formControlName="email" /></label>
        <button type="submit" [disabled]="form.invalid || busy()">Send reset link</button>
      }
      <a routerLink="/login">Back to sign in</a>
    </form>
  `,
})
export class ForgotPasswordPage {
  private readonly http = inject(HttpClient);
  private readonly api = inject(API_BASE);
  readonly busy = signal(false);
  readonly sent = signal(false);
  readonly form = inject(FormBuilder).nonNullable.group({ email: ['', [Validators.required, Validators.email]] });

  submit(): void {
    this.busy.set(true);
    this.http.post(`${this.api}/auth/forgot-password`, this.form.getRawValue()).subscribe({
      next: () => this.sent.set(true),
      error: () => this.sent.set(true),
    });
  }
}

@Component({
  selector: 'app-reset-password',
  imports: [ReactiveFormsModule, RouterLink],
  template: `
    <form class="card auth-card stack" [formGroup]="form" (ngSubmit)="submit()">
      <h2>Choose a new password</h2>
      @if (done()) {
        <p class="success">Password updated.</p>
        <a routerLink="/login">Sign in</a>
      } @else {
        <label>New password <input type="password" formControlName="password" autocomplete="new-password" /></label>
        @if (error()) {
          <p class="error">{{ error() }}</p>
        }
        <button type="submit" [disabled]="form.invalid || busy() || !token()">Save</button>
      }
    </form>
  `,
})
export class ResetPasswordPage {
  private readonly http = inject(HttpClient);
  private readonly api = inject(API_BASE);
  readonly token = input<string>('');
  readonly busy = signal(false);
  readonly done = signal(false);
  readonly error = signal('');
  readonly form = inject(FormBuilder).nonNullable.group({
    password: ['', [Validators.required, Validators.minLength(8)]],
  });

  submit(): void {
    this.busy.set(true);
    this.http
      .post(`${this.api}/auth/reset-password`, { token: this.token(), password: this.form.getRawValue().password })
      .subscribe({
        next: () => this.done.set(true),
        error: (e) => {
          this.error.set(apiError(e));
          this.busy.set(false);
        },
      });
  }
}

@Component({
  selector: 'app-verify-email',
  imports: [RouterLink],
  template: `
    <div class="card auth-card stack">
      <h2>Email verification</h2>
      @switch (state()) {
        @case ('pending') {
          <p class="muted">Verifying…</p>
        }
        @case ('ok') {
          <p class="success">Your email is confirmed. Thank you!</p>
        }
        @case ('error') {
          <p class="error">{{ error() }}</p>
        }
      }
      <a routerLink="/">Continue</a>
    </div>
  `,
})
export class VerifyEmailPage implements OnInit {
  private readonly http = inject(HttpClient);
  private readonly api = inject(API_BASE);
  private readonly auth = inject(AuthService);
  readonly token = input<string>('');
  readonly state = signal<'pending' | 'ok' | 'error'>('pending');
  readonly error = signal('');

  ngOnInit(): void {
    this.http.post(`${this.api}/auth/verify-email`, { token: this.token() }).subscribe({
      next: () => {
        this.state.set('ok');
        if (this.auth.isLoggedIn()) this.auth.refreshUser().subscribe();
      },
      error: (e) => {
        this.error.set(apiError(e, 'Verification failed'));
        this.state.set('error');
      },
    });
  }
}
