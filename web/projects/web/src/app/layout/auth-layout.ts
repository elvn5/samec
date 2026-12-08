import { ChangeDetectionStrategy, Component } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';

/** Signed-out frame: the big mark on the left, the form on the right. */
@Component({
  selector: 'app-auth-layout',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="auth">
      <div class="auth-mark" aria-hidden="true">
        <svg viewBox="0 0 32 32">
          <path
            fill="currentColor"
            d="M22.6 6.4C20.8 5.2 18.6 4.6 16.2 4.6c-5 0-8.6 2.7-8.6 6.7 0 3.6 2.6 5.3 7.3 6.4l2.3.5c2.8.6 3.9 1.4 3.9 2.9 0 1.8-1.9 3-4.8 3-3 0-5.4-1.2-7.2-3.2l-2.6 3c2.2 2.4 5.6 3.8 9.6 3.8 5.6 0 9.2-2.8 9.2-7.1 0-3.6-2.4-5.5-7.4-6.5l-2.4-.5c-2.4-.5-3.4-1.2-3.4-2.5 0-1.6 1.6-2.6 4-2.6 2 0 3.7.6 5.3 1.8z"
          />
        </svg>
      </div>
      <div class="auth-side">
        <h1 class="auth-title">Say it short.<br />Say it here.</h1>
        <h2 class="auth-sub">Join Erkek.</h2>
        <nav class="auth-tabs">
          <a routerLink="/login" routerLinkActive="active">Sign in</a>
          <a routerLink="/register" routerLinkActive="active">Create account</a>
        </nav>
        <router-outlet />
      </div>
    </div>
  `,
})
export class AuthLayout {}
