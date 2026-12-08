import { DestroyRef, Injectable, inject, signal } from '@angular/core';
import { SocialApi } from '@erkek/shared';

const POLL_MS = 60_000;

/** Unread notification count for the sidebar badge: polled every minute and on tab focus. */
@Injectable({ providedIn: 'root' })
export class UnreadService {
  private readonly api = inject(SocialApi);
  readonly count = signal(0);
  private timer: ReturnType<typeof setInterval> | null = null;

  /** Starts polling until the given scope (the app shell) is destroyed. */
  start(scope: DestroyRef): void {
    this.refresh();
    this.timer ??= setInterval(() => this.refresh(), POLL_MS);
    const onFocus = () => this.refresh();
    window.addEventListener('focus', onFocus);
    scope.onDestroy(() => {
      window.removeEventListener('focus', onFocus);
      if (this.timer) clearInterval(this.timer);
      this.timer = null;
    });
  }

  refresh(): void {
    this.api.unreadCount().subscribe({ next: (r) => this.count.set(r.count), error: () => undefined });
  }

  markAllRead(): void {
    this.count.set(0);
    this.api.markNotificationsRead().subscribe({ error: () => undefined });
  }
}
