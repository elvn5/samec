import { ChangeDetectionStrategy, Component, inject, viewChild } from '@angular/core';
import { FeedItem, SocialApi, apiError } from '@erkek/shared';
import { ConfirmationService, MessageService } from 'primeng/api';
import { FeedList, FeedLoader } from '../ui/feed-list';
import { PageHeader } from '../ui/page-header';

/** Posts the user opened, grouped by day, newest first. */
@Component({
  selector: 'app-history',
  imports: [PageHeader, FeedList],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <app-page-header title="History" subtitle="Posts you opened">
      <button actions type="button" class="pill-btn pill-danger-text" (click)="clearAll()">Clear all</button>
    </app-page-header>
    <app-feed
      [loader]="loader"
      [dayHeaders]="true"
      [removable]="true"
      (remove)="remove($event)"
      emptyTitle="Your history is empty"
      emptyText="Posts you open will show up here, so you can find them again."
    />
  `,
})
export class HistoryPage {
  private readonly api = inject(SocialApi);
  private readonly toast = inject(MessageService);
  private readonly confirm = inject(ConfirmationService);
  private readonly feed = viewChild.required(FeedList);
  protected readonly loader: FeedLoader = (cursor) => this.api.history(cursor);

  protected remove(item: FeedItem): void {
    this.feed().drop(item.post);
    this.api.removeFromHistory(item.post.id).subscribe({
      error: (err) => this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 }),
    });
  }

  protected clearAll(): void {
    this.confirm.confirm({
      header: 'Clear all history?',
      message: 'Every post you opened will be removed from this list. This can’t be undone.',
      acceptLabel: 'Clear',
      rejectLabel: 'Cancel',
      acceptButtonStyleClass: 'p-button-danger',
      rejectButtonStyleClass: 'p-button-secondary p-button-outlined',
      accept: () =>
        this.api.clearHistory().subscribe({
          next: () => this.feed().reset(),
          error: (err) => this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 }),
        }),
    });
  }
}
