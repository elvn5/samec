import { HttpClient } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { API_BASE, AuthService, TelegramLink, User, apiError } from '@samec/shared';

@Component({
  selector: 'app-profile',
  imports: [ReactiveFormsModule],
  template: `
    <div class="stack">
      <form class="card stack" [formGroup]="profile" (ngSubmit)="saveProfile()">
        <h2>Profile</h2>
        <p class="muted">{{ auth.user()?.email }}</p>
        <label>Name <input formControlName="name" /></label>
        @if (profileMsg()) { <p class="success">{{ profileMsg() }}</p> }
        <div class="row"><button type="submit">Save</button></div>
      </form>

      <form class="card stack" [formGroup]="password" (ngSubmit)="changePassword()">
        <h2>Password</h2>
        <label>Current password <input type="password" formControlName="currentPassword" autocomplete="current-password" /></label>
        <label>New password <input type="password" formControlName="newPassword" autocomplete="new-password" /></label>
        @if (passwordMsg()) { <p [class]="passwordOk() ? 'success' : 'error'">{{ passwordMsg() }}</p> }
        <div class="row"><button type="submit" [disabled]="password.invalid">Change password</button></div>
      </form>

      <section class="card stack">
        <h2>Telegram</h2>
        @if (auth.user()?.telegramChatId) {
          <p>Linked{{ auth.user()?.telegramUsername ? ' as @' + auth.user()?.telegramUsername : '' }}.</p>
          <div class="row"><button class="secondary" (click)="unlinkTelegram()">Unlink</button></div>
        } @else if (link(); as l) {
          @if (l.url) {
            <p>Open the bot and press <b>Start</b>: <a [href]="l.url" target="_blank" rel="noopener">{{ l.url }}</a></p>
          } @else {
            <p>Send <code>/start {{ l.code }}</code> to the bot.</p>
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

  saveProfile(): void {
    this.http.patch<User>(`${API_BASE}/me`, this.profile.getRawValue()).subscribe((u) => {
      this.auth.setUser(u);
      this.profileMsg.set('Saved');
    });
  }

  changePassword(): void {
    this.http.post(`${API_BASE}/me/password`, this.password.getRawValue()).subscribe({
      next: () => {
        this.passwordOk.set(true);
        this.passwordMsg.set('Password changed');
        this.password.reset();
      },
      error: (e) => {
        this.passwordOk.set(false);
        this.passwordMsg.set(apiError(e));
      },
    });
  }

  linkTelegram(): void {
    this.http.post<TelegramLink>(`${API_BASE}/me/telegram`, {}).subscribe((l) => this.link.set(l));
  }

  unlinkTelegram(): void {
    this.http.delete(`${API_BASE}/me/telegram`).subscribe(() => this.refresh());
  }

  refresh(): void {
    this.auth.refreshUser().subscribe(() => this.link.set(null));
  }
}
