import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import { Profile, SocialApi, UserSummary, apiError } from '@samec/shared';
import { ProgressSpinner } from 'primeng/progressspinner';
import { displayName } from '../core/format';
import { PageHeader } from '../ui/page-header';
import { UserCell } from '../ui/user-cell';

/** Followers / Following lists of a profile. */
@Component({
  selector: 'app-follows',
  imports: [RouterLink, PageHeader, UserCell, ProgressSpinner],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header
      [back]="true"
      [title]="profile() ? name(profile()!) : '@' + username()"
      [subtitle]="'@' + username()"
    >
      <nav class="tabs" role="tablist">
        <a role="tab" [routerLink]="['/', username(), 'followers']" [class.active]="direction() === 'followers'"
          ><span>Followers</span></a
        >
        <a role="tab" [routerLink]="['/', username(), 'following']" [class.active]="direction() === 'following'"
          ><span>Following</span></a
        >
      </nav>
    </app-page-header>
    @for (u of items(); track u.id) {
      <app-user-cell [user]="u" />
    }
    @if (error()) {
      <p class="feed-message">{{ error() }}</p>
    } @else if (loading()) {
      <div class="feed-loading"><p-progress-spinner strokeWidth="4" styleClass="spinner" /></div>
    } @else if (done() && items().length === 0) {
      <div class="empty">
        @if (direction() === 'followers') {
          <h2>Looking for followers?</h2>
          <p>When someone follows this account, they’ll show up here.</p>
        } @else {
          <h2>Not following anyone yet</h2>
          <p>Accounts this person follows will show up here.</p>
        }
      </div>
    }
    <div #sentinel class="feed-sentinel"></div>
  `,
})
export class FollowsPage {
  private readonly api = inject(SocialApi);
  readonly username = input.required<string>();
  readonly direction = input<'followers' | 'following'>('followers');

  protected readonly profile = signal<Profile | null>(null);
  protected readonly items = signal<UserSummary[]>([]);
  protected readonly loading = signal(false);
  protected readonly done = signal(false);
  protected readonly error = signal('');
  private cursor: string | null = null;
  private readonly sentinel = viewChild.required<ElementRef<HTMLElement>>('sentinel');
  protected name = displayName;

  constructor() {
    effect(() => {
      const username = this.username();
      this.direction();
      untracked(() => {
        this.items.set([]);
        this.cursor = null;
        this.done.set(false);
        this.loading.set(false);
        this.error.set('');
        this.more();
        this.api.profile(username).subscribe({ next: (p) => this.profile.set(p), error: () => undefined });
      });
    });
    const destroy = inject(DestroyRef);
    afterNextRender(() => {
      const io = new IntersectionObserver((e) => e[0].isIntersecting && this.more(), { rootMargin: '600px' });
      io.observe(this.sentinel().nativeElement);
      destroy.onDestroy(() => io.disconnect());
    });
  }

  private more(): void {
    if (this.loading() || this.done()) return;
    this.loading.set(true);
    this.api.follows(this.username(), this.direction(), this.cursor).subscribe({
      next: (page) => {
        this.items.update((all) => [...all, ...page.items]);
        this.cursor = page.nextCursor;
        this.done.set(!page.nextCursor);
        this.loading.set(false);
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(apiError(err));
      },
    });
  }
}
