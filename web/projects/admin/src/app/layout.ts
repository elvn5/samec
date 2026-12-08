import { Component, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '@erkek/shared';
import { AdminApi } from './admin-api';

@Component({
  selector: 'adm-layout',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <div class="shell">
      <nav class="sidebar">
        <div class="brand">Erkek Admin</div>
        <a routerLink="/" routerLinkActive="active" [routerLinkActiveOptions]="{ exact: true }">Dashboard</a>
        <h4>Tables</h4>
        @for (t of api.tables(); track t.name) {
          <a [routerLink]="['/tables', t.name]" routerLinkActive="active">{{ t.name }}</a>
        }
        <span class="spacer"></span>
        <p class="muted">{{ auth.user()?.email }}</p>
        <button class="secondary" (click)="logout()">Sign out</button>
      </nav>
      <main class="content">
        <router-outlet />
      </main>
    </div>
  `,
})
export class Layout {
  protected readonly api = inject(AdminApi);
  protected readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  constructor() {
    this.api.loadTables().subscribe();
  }

  logout(): void {
    this.auth.logout();
    this.router.navigate(['/login']);
  }
}
