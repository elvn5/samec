import { Component, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService, apiError } from '@samec/shared';

@Component({
  selector: 'adm-login',
  imports: [ReactiveFormsModule],
  template: `
    <form class="card auth-card stack" [formGroup]="form" (ngSubmit)="submit()">
      <h2>Admin panel</h2>
      <label>Email <input type="email" formControlName="email" autocomplete="username" /></label>
      <label>Password <input type="password" formControlName="password" autocomplete="current-password" /></label>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
      <button type="submit" [disabled]="form.invalid || busy()">Sign in</button>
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
      next: (r) => {
        if (r.user.role !== 'admin') {
          this.auth.logout();
          this.error.set('This account is not an administrator');
          this.busy.set(false);
          return;
        }
        this.router.navigateByUrl(this.returnUrl() || '/');
      },
      error: (e) => {
        this.error.set(apiError(e));
        this.busy.set(false);
      },
    });
  }
}
