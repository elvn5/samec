import { ChangeDetectionStrategy, Component, computed, inject, signal, viewChild } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { HomeTab, SocialApi } from '@samec/shared';
import { ComposeService } from '../core/compose.service';
import { Composer } from '../ui/composer';
import { FeedList, FeedLoader } from '../ui/feed-list';
import { PageHeader } from '../ui/page-header';

const TAB_KEY = 'samec.homeTab';

@Component({
  selector: 'app-home',
  imports: [PageHeader, Composer, FeedList],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header class="home-header">
      <nav class="tabs" role="tablist">
        <button type="button" role="tab" [class.active]="tab() === 'for_you'" (click)="select('for_you')">
          <span>For you</span>
        </button>
        <button type="button" role="tab" [class.active]="tab() === 'following'" (click)="select('following')">
          <span>Following</span>
        </button>
      </nav>
    </app-page-header>
    <div class="inline-composer"><app-composer /></div>
    <app-feed
      [loader]="loader()"
      [emptyTitle]="tab() === 'following' ? 'Welcome to your timeline' : 'No posts yet'"
      [emptyText]="
        tab() === 'following'
          ? 'Posts from you and the accounts you follow show up here. Find people in Explore.'
          : 'Be the first: write something above.'
      "
    />
  `,
})
export class HomePage {
  private readonly api = inject(SocialApi);
  protected readonly tab = signal<HomeTab>(
    (localStorage.getItem(TAB_KEY) as HomeTab | null) === 'following' ? 'following' : 'for_you',
  );
  protected readonly loader = computed<FeedLoader>(() => {
    const tab = this.tab();
    return (cursor) => this.api.feed(tab, cursor);
  });
  private readonly feed = viewChild.required(FeedList);

  constructor() {
    // New top-level posts appear at the top of both timelines.
    inject(ComposeService)
      .posted.pipe(takeUntilDestroyed())
      .subscribe((p) => {
        if (!p.replyToId) this.feed().prepend(p);
      });
  }

  protected select(tab: HomeTab): void {
    if (tab === this.tab()) {
      window.scrollTo({ top: 0, behavior: 'smooth' });
      return;
    }
    localStorage.setItem(TAB_KEY, tab);
    this.tab.set(tab);
  }
}
