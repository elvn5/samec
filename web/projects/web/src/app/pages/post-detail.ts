import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, computed, effect, inject, input, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import { Post, PostDetail, SocialApi, apiError } from '@samec/shared';
import { MessageService } from 'primeng/api';
import { ProgressSpinner } from 'primeng/progressspinner';
import { ComposeService } from '../core/compose.service';
import { compactNumber, displayName, fullTime } from '../core/format';
import { Avatar } from '../ui/avatar';
import { Composer } from '../ui/composer';
import { FeedList, FeedLoader } from '../ui/feed-list';
import { PageHeader } from '../ui/page-header';
import { PostCard } from '../ui/post-card';
import { RichText } from '../ui/rich-text';

/** A post on its own page: the thread above it, the post in large type, the reply box and replies. */
@Component({
  selector: 'app-post-detail',
  imports: [RouterLink, PageHeader, PostCard, Avatar, RichText, Composer, FeedList, ProgressSpinner],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header [back]="true" title="Post" />
    @if (detail(); as d) {
      @for (a of d.ancestors; track a.id) {
        <app-post [post]="a" [threadLine]="true" [showReplyingTo]="false" />
      }
      <article class="post-focus">
        @let p = d.post;
        <div class="post-focus-head">
          <app-avatar [user]="p.author" />
          <div class="grow">
            <a class="post-name" [routerLink]="['/', p.author.username]">{{ name(p.author) }}</a>
            <div>
              <a class="post-handle" [routerLink]="['/', p.author.username]">&#64;{{ p.author.username }}</a>
            </div>
          </div>
        </div>
        @if (p.replyToUsername && !d.ancestors.length) {
          <div class="post-replying">
            Replying to <a [routerLink]="['/', p.replyToUsername]">&#64;{{ p.replyToUsername }}</a>
          </div>
        }
        <div class="post-focus-text"><app-rich-text [text]="p.body" /></div>
        <div class="post-focus-time muted">
          {{ time(p.createdAt) }} · <b class="text">{{ count(p.viewCount) }}</b>
          {{ p.viewCount === 1 ? 'View' : 'Views' }}
        </div>
        <div class="post-focus-actions">
          <app-post [post]="p" class="actions-only" (deleted)="gone()" />
        </div>
      </article>
      <div class="inline-composer reply-composer">
        <app-composer [replyTo]="d.post" [compact]="true" />
      </div>
      <app-feed [loader]="replies()" emptyTitle="" />
    } @else if (missing()) {
      <div class="empty">
        <h2>Hmm…this page doesn’t exist.</h2>
        <p>The post may have been deleted.</p>
      </div>
    } @else {
      <div class="feed-loading"><p-progress-spinner strokeWidth="4" styleClass="spinner" /></div>
    }
  `,
})
export class PostDetailPage {
  private readonly api = inject(SocialApi);
  private readonly router = inject(Router);
  private readonly toast = inject(MessageService);

  readonly id = input.required<string>();
  readonly username = input<string>('');

  protected readonly detail = signal<PostDetail | null>(null);
  protected readonly missing = signal(false);
  protected readonly replies = computed<FeedLoader>(() => {
    const id = this.id();
    return (cursor) => this.api.replies(id, cursor);
  });
  private readonly feed = viewChild(FeedList);
  protected name = displayName;
  protected time = fullTime;
  protected count = compactNumber;

  constructor() {
    effect(() => {
      const id = this.id();
      this.detail.set(null);
      this.missing.set(false);
      this.api.post(id).subscribe({
        next: (d) => {
          this.detail.set(d);
          window.scrollTo({ top: 0 });
          this.api.recordView(id).subscribe({ error: () => undefined }); // History
        },
        error: (err: HttpErrorResponse) => {
          if (err.status === 404) this.missing.set(true);
          else this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 });
        },
      });
    });
    inject(ComposeService)
      .posted.pipe(takeUntilDestroyed())
      .subscribe((p: Post) => {
        const d = this.detail();
        if (d && p.replyToId === d.post.id) {
          this.feed()?.prepend(p);
          this.detail.set({ ...d, post: { ...d.post, replyCount: d.post.replyCount + 1 } });
        }
      });
  }

  protected gone(): void {
    this.router.navigate(['/home']);
  }
}
