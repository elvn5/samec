import { ChangeDetectionStrategy, Component, computed, inject, input, linkedSignal, output } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { AuthService, Post, SocialApi, UserRef, apiError } from '@erkek/shared';
import { ConfirmationService, MenuItem, MessageService } from 'primeng/api';
import { Menu } from 'primeng/menu';
import { Tooltip } from 'primeng/tooltip';
import { ComposeService } from '../core/compose.service';
import { compactNumber, displayName, fullTime, relativeTime } from '../core/format';
import { Avatar } from './avatar';
import { RichText } from './rich-text';

/** One post in a timeline: header, text and the reply / repost / like / views / share row. */
@Component({
  selector: 'app-post',
  imports: [RouterLink, Avatar, RichText, Menu, Tooltip],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @let p = state();
    <article
      class="post"
      [class.has-thread]="threadLine()"
      (click)="open($event)"
      (keydown.enter)="open($event)"
      tabindex="-1"
    >
      @if (repostedBy(); as r) {
        <div class="post-context">
          <i class="pi pi-sync"></i>
          <a [routerLink]="['/', r.username]" (click)="$event.stopPropagation()"
            >{{ r.id === auth.user()?.id ? 'You' : name(r) }} reposted</a
          >
        </div>
      }
      <div class="post-row">
        <div class="post-gutter">
          <app-avatar [user]="p.author" />
          @if (threadLine()) {
            <div class="thread-line"></div>
          }
        </div>
        <div class="post-main">
          <div class="post-head">
            <a class="post-name" [routerLink]="['/', p.author.username]" (click)="$event.stopPropagation()">{{
              name(p.author)
            }}</a>
            <a class="post-handle" [routerLink]="['/', p.author.username]" (click)="$event.stopPropagation()"
              >&#64;{{ p.author.username }}</a
            >
            <span class="muted">·</span>
            <a
              class="post-time"
              [routerLink]="permalink()"
              [pTooltip]="full()"
              tooltipPosition="bottom"
              (click)="$event.stopPropagation()"
              >{{ relative() }}</a
            >
            <span class="spacer"></span>
            <button
              type="button"
              class="icon-btn post-more"
              aria-label="More"
              (click)="$event.stopPropagation(); menu.toggle($event)"
            >
              <i class="pi pi-ellipsis-h"></i>
            </button>
          </div>
          @if (p.replyToUsername && showReplyingTo()) {
            <div class="post-replying">
              Replying to
              <a [routerLink]="['/', p.replyToUsername]" (click)="$event.stopPropagation()"
                >&#64;{{ p.replyToUsername }}</a
              >
            </div>
          }
          <div class="post-text"><app-rich-text [text]="p.body" /></div>
          <div class="post-actions" role="group">
            <button
              type="button"
              class="action action-reply"
              pTooltip="Reply"
              tooltipPosition="bottom"
              (click)="reply($event)"
            >
              <span class="action-icon"><i class="pi pi-comment"></i></span>
              <span class="action-count">{{ count(p.replyCount) }}</span>
            </button>
            <button
              type="button"
              class="action action-repost"
              [class.on]="p.reposted"
              [pTooltip]="p.reposted ? 'Undo repost' : 'Repost'"
              tooltipPosition="bottom"
              (click)="toggleRepost($event)"
            >
              <span class="action-icon"><i class="pi pi-sync"></i></span>
              <span class="action-count">{{ count(p.repostCount) }}</span>
            </button>
            <button
              type="button"
              class="action action-like"
              [class.on]="p.liked"
              [pTooltip]="p.liked ? 'Unlike' : 'Like'"
              tooltipPosition="bottom"
              (click)="toggleLike($event)"
            >
              <span class="action-icon"><i [class]="p.liked ? 'pi pi-heart-fill' : 'pi pi-heart'"></i></span>
              <span class="action-count">{{ count(p.likeCount) }}</span>
            </button>
            <a
              class="action action-views"
              [routerLink]="permalink()"
              pTooltip="Views"
              tooltipPosition="bottom"
              (click)="$event.stopPropagation()"
            >
              <span class="action-icon"><i class="pi pi-chart-bar"></i></span>
              <span class="action-count">{{ count(p.viewCount) }}</span>
            </a>
            <button
              type="button"
              class="action action-share"
              pTooltip="Copy link"
              tooltipPosition="bottom"
              (click)="share($event)"
            >
              <span class="action-icon"><i class="pi pi-upload"></i></span>
            </button>
          </div>
        </div>
      </div>
    </article>
    <p-menu #menu [model]="menuItems()" [popup]="true" appendTo="body" />
  `,
})
export class PostCard {
  protected readonly auth = inject(AuthService);
  private readonly api = inject(SocialApi);
  private readonly router = inject(Router);
  private readonly compose = inject(ComposeService);
  private readonly toast = inject(MessageService);
  private readonly confirm = inject(ConfirmationService);

  readonly post = input.required<Post>();
  readonly repostedBy = input<UserRef | null>(null);
  /** Draws the line to the next post (thread ancestors). */
  readonly threadLine = input(false);
  readonly showReplyingTo = input(true);
  readonly deleted = output<Post>();

  protected readonly state = linkedSignal(() => this.post());
  protected readonly permalink = computed(() => ['/', this.state().author.username, 'status', this.state().id]);
  protected readonly relative = computed(() => relativeTime(this.state().createdAt));
  protected readonly full = computed(() => fullTime(this.state().createdAt));
  protected readonly menuItems = computed<MenuItem[]>(() => {
    const items: MenuItem[] = [{ label: 'Copy link', icon: 'pi pi-link', command: () => this.copyLink() }];
    if (this.state().author.id === this.auth.user()?.id) {
      items.unshift({ label: 'Delete', icon: 'pi pi-trash', styleClass: 'menu-danger', command: () => this.remove() });
    }
    return items;
  });

  protected name = displayName;

  protected count(n: number): string {
    return n > 0 ? compactNumber(n) : '';
  }

  protected open(e: Event): void {
    if (window.getSelection()?.toString()) return; // the user is selecting text
    if ((e.target as HTMLElement).closest('a, button')) return;
    this.router.navigate(this.permalink());
  }

  protected reply(e: Event): void {
    e.stopPropagation();
    this.compose.compose(this.state());
  }

  protected toggleLike(e: Event): void {
    e.stopPropagation();
    const before = this.state();
    const on = !before.liked;
    this.state.set({ ...before, liked: on, likeCount: before.likeCount + (on ? 1 : -1) });
    this.api.like(before.id, on).subscribe({
      next: (p) => this.state.set(p),
      error: (err) => this.fail(before, err),
    });
  }

  protected toggleRepost(e: Event): void {
    e.stopPropagation();
    const before = this.state();
    const on = !before.reposted;
    this.state.set({ ...before, reposted: on, repostCount: before.repostCount + (on ? 1 : -1) });
    this.api.repost(before.id, on).subscribe({
      next: (p) => this.state.set(p),
      error: (err) => this.fail(before, err),
    });
  }

  protected share(e: Event): void {
    e.stopPropagation();
    this.copyLink();
  }

  private copyLink(): void {
    const url = `${location.origin}/${this.state().author.username}/status/${this.state().id}`;
    navigator.clipboard?.writeText(url).then(
      () => this.toast.add({ severity: 'info', summary: 'Copied to clipboard', life: 2500 }),
      () => this.toast.add({ severity: 'error', summary: 'Could not copy the link', life: 3000 }),
    );
  }

  private remove(): void {
    this.confirm.confirm({
      header: 'Delete post?',
      message:
        'This can’t be undone and it will be removed from your profile, the timeline of any accounts that follow you, and from search results.',
      acceptLabel: 'Delete',
      rejectLabel: 'Cancel',
      acceptButtonStyleClass: 'p-button-danger',
      rejectButtonStyleClass: 'p-button-secondary p-button-outlined',
      accept: () =>
        this.api.deletePost(this.state().id).subscribe({
          next: () => {
            this.toast.add({ severity: 'info', summary: 'Your post was deleted', life: 2500 });
            this.deleted.emit(this.state());
          },
          error: (err) => this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 }),
        }),
    });
  }

  private fail(before: Post, err: unknown): void {
    this.state.set(before);
    this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 });
  }
}
