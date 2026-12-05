import { Component, inject } from '@angular/core';
import { Router, RouterLink, RouterOutlet } from '@angular/router';
import { AuthService } from '@samec/shared';

@Component({
  selector: 'app-root',
  imports: [RouterOutlet, RouterLink],
  template: `
    <header class="topbar">
      <div class="container row">
        <a class="brand" routerLink="/">Samec</a>
        <span class="spacer"></span>
        @if (auth.user(); as user) {
          <a routerLink="/profile">{{ user.name || user.email }}</a>
          <button class="secondary" (click)="logout()">Sign out</button>
        } @else {
          <a routerLink="/login">Sign in</a>
          <a class="btn" routerLink="/register">Sign up</a>
        }
      </div>
    </header>
    <main class="container">
      <router-outlet />
    </main>
  `,
})
export class App {
  protected readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  logout(): void {
    this.auth.logout();
    this.router.navigate(['/login']);
  }
}
