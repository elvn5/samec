import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  ElementRef,
  afterNextRender,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { FeedItem, FeedPage, Post, apiError } from '@erkek/shared';
import { ProgressSpinner } from 'primeng/progressspinner';
import { Observable, Subscription } from 'rxjs';
import { dayLabel } from '../core/format';
import { PostCard } from './post-card';

export type FeedLoader = (cursor: string | null) => Observable<FeedPage>;

/** Infinite timeline: loads pages from `loader` as the user scrolls to the end. */
@Component({
  selector: 'app-feed',
  imports: [PostCard, ProgressSpinner],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @for (item of items(); track item.post.id + (item.repostedBy?.id ?? '')) {
      @let heading = dayHeaders() ? dayHeading(item, $index) : null;
      @if (heading) {
        <h3 class="feed-day">{{ heading }}</h3>
      }
      <div class="feed-item">
        <app-post [post]="item.post" [repostedBy]="item.repostedBy" (deleted)="drop($event)" />
        @if (removable()) {
          <button
            type="button"
            class="icon-btn feed-remove"
            aria-label="Remove from history"
            title="Remove from history"
            (click)="remove.emit(item)"
          >
            <i class="pi pi-times"></i>
          </button>
        }
      </div>
    }
    @if (error()) {
      <div class="feed-message">
        <p>{{ error() }}</p>
        <button type="button" class="pill-btn pill-accent" (click)="more()">Retry</button>
      </div>
    } @else if (loading()) {
      <div class="feed-loading"><p-progress-spinner strokeWidth="4" styleClass="spinner" /></div>
    } @else if (done() && items().length === 0) {
      <div class="empty">
        <h2>{{ emptyTitle() }}</h2>
        <p>{{ emptyText() }}</p>
      </div>
    }
    <div #sentinel class="feed-sentinel"></div>
  `,
})
export class FeedList {
  readonly loader = input.required<FeedLoader>();
  readonly emptyTitle = input('Nothing to see here — yet');
  readonly emptyText = input('');
  readonly dayHeaders = input(false);
  readonly removable = input(false);
  readonly remove = output<FeedItem>();

  readonly items = signal<FeedItem[]>([]);
  protected readonly loading = signal(false);
  protected readonly done = signal(false);
  protected readonly error = signal('');
  private cursor: string | null = null;
  private sub?: Subscription;
  private readonly sentinel = viewChild.required<ElementRef<HTMLElement>>('sentinel');

  constructor() {
    // A new loader (another tab, another profile) starts the list over.
    effect(() => {
      this.loader();
      untracked(() => this.reset());
    });
    const destroy = inject(DestroyRef);
    afterNextRender(() => {
      const io = new IntersectionObserver((entries) => entries[0].isIntersecting && this.more(), {
        rootMargin: '600px',
      });
      io.observe(this.sentinel().nativeElement);
      destroy.onDestroy(() => io.disconnect());
    });
    destroy.onDestroy(() => this.sub?.unsubscribe());
  }

  reset(): void {
    this.sub?.unsubscribe();
    this.items.set([]);
    this.cursor = null;
    this.done.set(false);
    this.loading.set(false);
    this.error.set('');
    this.more();
  }

  /** Puts a freshly published post at the top. */
  prepend(post: Post): void {
    this.items.update((all) => [{ post, repostedBy: null, at: post.createdAt }, ...all]);
  }

  drop(post: Post): void {
    this.items.update((all) => all.filter((i) => i.post.id !== post.id));
  }

  protected more(): void {
    if (this.loading() || this.done()) return;
    this.loading.set(true);
    this.error.set('');
    this.sub = this.loader()(this.cursor).subscribe({
      next: (page) => {
        this.items.update((all) => [...all, ...page.items]);
        this.cursor = page.nextCursor;
        this.done.set(!page.nextCursor);
        this.loading.set(false);
        // Short pages may leave the sentinel visible: keep filling the screen.
        if (page.nextCursor) queueMicrotask(() => this.fillScreen());
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(apiError(err, 'Something went wrong. Try reloading.'));
      },
    });
  }

  private fillScreen(): void {
    const rect = this.sentinel().nativeElement.getBoundingClientRect();
    if (rect.top < window.innerHeight + 600) this.more();
  }

  protected dayHeading(item: FeedItem, index: number): string | null {
    const label = dayLabel(item.at);
    const prev = this.items()[index - 1];
    return !prev || dayLabel(prev.at) !== label ? label : null;
  }
}
