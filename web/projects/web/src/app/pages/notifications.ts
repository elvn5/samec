import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { Notification, SocialApi, apiError } from '@samec/shared';
import { ProgressSpinner } from 'primeng/progressspinner';
import { Subscription } from 'rxjs';
import { displayName } from '../core/format';
import { UnreadService } from '../core/unread.service';
import { Avatar } from '../ui/avatar';
import { PageHeader } from '../ui/page-header';
import { PostCard } from '../ui/post-card';
import { RichText } from '../ui/rich-text';

type Filter = 'all' | 'mentions';

const VERB: Record<string, string> = {
  like: 'liked your post',
  repost: 'reposted your post',
  follow: 'followed you',
};
const ICON: Record<string, string> = { like: 'pi pi-heart-fill', repost: 'pi pi-sync', follow: 'pi pi-user' };

@Component({
  selector: 'app-notifications',
  imports: [RouterLink, PageHeader, PostCard, Avatar, RichText, ProgressSpinner],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="Notifications">
      <nav class="tabs" role="tablist">
        <a role="tab" routerLink="/notifications" [class.active]="active() === 'all'"><span>All</span></a>
        <a
          role="tab"
          routerLink="/notifications"
          [queryParams]="{ filter: 'mentions' }"
          [class.active]="active() === 'mentions'"
          ><span>Mentions</span></a
        >
      </nav>
    </app-page-header>

    @for (n of items(); track n.id) {
      @if ((n.kind === 'reply' || n.kind === 'mention') && n.post) {
        <div [class.unread]="!n.read"><app-post [post]="n.post" /></div>
      } @else {
        <div
          class="notification"
          [class.unread]="!n.read"
          role="link"
          tabindex="0"
          (click)="open(n)"
          (keydown.enter)="open(n)"
        >
          <div [class]="'notification-icon kind-' + n.kind">
            <i [class]="icon(n.kind)"></i>
          </div>
          <div class="grow">
            <app-avatar [user]="n.actor" [size]="32" />
            <p class="notification-text">
              <a [routerLink]="['/', n.actor.username]" (click)="$event.stopPropagation()"
                ><b>{{ name(n.actor) }}</b></a
              >
              {{ verb(n.kind) }}
            </p>
            @if (n.post) {
              <div class="notification-post muted"><app-rich-text [text]="n.post.body" /></div>
            }
          </div>
        </div>
      }
    }

    @if (error()) {
      <p class="feed-message">{{ error() }}</p>
    } @else if (loading()) {
      <div class="feed-loading"><p-progress-spinner strokeWidth="4" styleClass="spinner" /></div>
    } @else if (done() && items().length === 0) {
      <div class="empty">
        @if (active() === 'mentions') {
          <h2>Nothing to see here — yet</h2>
          <p>When someone mentions you or replies to you, you’ll find it here.</p>
        } @else {
          <h2>Nothing to see here — yet</h2>
          <p>Likes, reposts, replies and new followers will show up here.</p>
        }
      </div>
    }
    <div #sentinel class="feed-sentinel"></div>
  `,
})
export class NotificationsPage {
  private readonly api = inject(SocialApi);
  private readonly router = inject(Router);
  private readonly unread = inject(UnreadService);

  readonly filter = input<string>('');
  protected readonly active = computed<Filter>(() => (this.filter() === 'mentions' ? 'mentions' : 'all'));
  protected readonly items = signal<Notification[]>([]);
  protected readonly loading = signal(false);
  protected readonly done = signal(false);
  protected readonly error = signal('');
  private cursor: string | null = null;
  private sub?: Subscription;
  private readonly sentinel = viewChild.required<ElementRef<HTMLElement>>('sentinel');
  protected name = displayName;

  constructor() {
    effect(() => {
      this.active();
      untracked(() => {
        this.sub?.unsubscribe();
        this.items.set([]);
        this.cursor = null;
        this.done.set(false);
        this.loading.set(false);
        this.more();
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
    const first = this.items().length === 0;
    this.sub = this.api.notifications(this.active(), this.cursor).subscribe({
      next: (page) => {
        this.items.update((all) => [...all, ...page.items]);
        this.cursor = page.nextCursor;
        this.done.set(!page.nextCursor);
        this.loading.set(false);
        if (first) this.unread.markAllRead(); // they stay highlighted until the next visit
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(apiError(err));
      },
    });
  }

  protected verb(kind: string): string {
    return VERB[kind] ?? '';
  }

  protected icon(kind: string): string {
    return ICON[kind] ?? 'pi pi-bell';
  }

  protected open(n: Notification): void {
    if (n.post) this.router.navigate(['/', n.post.author.username, 'status', n.post.id]);
    else this.router.navigate(['/', n.actor.username]);
  }
}
