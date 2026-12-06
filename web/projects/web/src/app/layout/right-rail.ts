import { ChangeDetectionStrategy, Component, computed, inject, signal } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { NavigationEnd, Router, RouterLink } from '@angular/router';
import { SocialApi, Trend, UserSummary } from '@samec/shared';
import { filter, map } from 'rxjs';
import { compactNumber } from '../core/format';
import { UserCell } from '../ui/user-cell';

/** Right column: search, trending hashtags and who to follow. */
@Component({
  selector: 'app-right-rail',
  imports: [FormsModule, RouterLink, UserCell],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="rail-inner">
      @if (!onExplore()) {
        <form class="search" role="search" (ngSubmit)="search()">
          <i class="pi pi-search"></i>
          <input name="q" placeholder="Search" [(ngModel)]="query" aria-label="Search" autocomplete="off" />
        </form>
      }
      <section class="rail-card">
        <h2>What’s happening</h2>
        @for (t of trends(); track t.tag) {
          <a class="trend" routerLink="/explore" [queryParams]="{ q: t.tag }">
            <span class="muted trend-meta">Trending</span>
            <b>{{ t.tag }}</b>
            <span class="muted trend-meta">{{ count(t.posts) }} {{ t.posts === 1 ? 'post' : 'posts' }}</span>
          </a>
        } @empty {
          <p class="rail-empty muted">No trends yet. Use #hashtags in your posts.</p>
        }
      </section>
      @if (people().length) {
        <section class="rail-card">
          <h2>Who to follow</h2>
          @for (u of people(); track u.id) {
            <app-user-cell [user]="u" [showBio]="false" />
          }
          <a class="rail-more" routerLink="/explore" [queryParams]="{ tab: 'people' }">Show more</a>
        </section>
      }
      <footer class="rail-footer muted">© {{ year }} Samec</footer>
    </div>
  `,
})
export class RightRail {
  private readonly api = inject(SocialApi);
  private readonly router = inject(Router);
  protected readonly trends = signal<Trend[]>([]);
  protected readonly people = signal<UserSummary[]>([]);
  protected readonly year = new Date().getFullYear();
  protected query = '';
  protected count = compactNumber;

  private readonly url = toSignal(
    this.router.events.pipe(
      filter((e) => e instanceof NavigationEnd),
      map((e) => e.urlAfterRedirects),
    ),
    { initialValue: this.router.url },
  );
  protected readonly onExplore = computed(() => this.url().startsWith('/explore'));

  constructor() {
    this.api.trends().subscribe({ next: (t) => this.trends.set(t.slice(0, 5)), error: () => undefined });
    this.api.whoToFollow().subscribe({ next: (u) => this.people.set(u.slice(0, 3)), error: () => undefined });
  }

  protected search(): void {
    const q = this.query.trim();
    if (q) this.router.navigate(['/explore'], { queryParams: { q } });
  }
}
