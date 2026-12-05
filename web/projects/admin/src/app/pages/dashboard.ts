import { Component, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { Stats } from '@samec/shared';
import { AdminApi } from '../admin-api';

@Component({
  selector: 'adm-dashboard',
  imports: [RouterLink],
  template: `
    <h1>Dashboard</h1>
    @if (stats(); as s) {
      <div class="stats">
        <div class="card stat">
          <span class="muted">Users</span><b>{{ s.users }}</b>
        </div>
        <div class="card stat">
          <span class="muted">Verified</span><b>{{ s.verifiedUsers }}</b>
        </div>
        <div class="card stat">
          <span class="muted">New in 7 days</span><b>{{ s.usersLast7Days }}</b>
        </div>
        <div class="card stat">
          <span class="muted">Active sessions</span><b>{{ s.activeSessions }}</b>
        </div>
        <div class="card stat">
          <span class="muted">Telegram linked</span><b>{{ s.telegramLinked }}</b>
        </div>
        <div class="card stat">
          <span class="muted">Notes</span><b>{{ s.notes }}</b>
        </div>
        <div class="card stat">
          <span class="muted">Database size</span><b>{{ s.databaseSizeMiB }} MiB</b>
        </div>
      </div>
    }
    <h2>Tables</h2>
    <div class="card table-wrap">
      <table>
        <thead>
          <tr>
            <th>Table</th>
            <th>Rows (estimate)</th>
            <th>Columns</th>
            <th>Primary key</th>
          </tr>
        </thead>
        <tbody>
          @for (t of api.tables(); track t.name) {
            <tr>
              <td>
                <a [routerLink]="['/tables', t.name]">{{ t.name }}</a>
              </td>
              <td>{{ t.rowEstimate }}</td>
              <td>{{ t.columns.length }}</td>
              <td>{{ t.primaryKey || '— (read-only)' }}</td>
            </tr>
          }
        </tbody>
      </table>
    </div>
  `,
})
export class DashboardPage {
  protected readonly api = inject(AdminApi);
  readonly stats = signal<Stats | null>(null);

  constructor() {
    this.api.stats().subscribe((s) => this.stats.set(s));
  }
}
