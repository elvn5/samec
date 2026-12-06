import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { segments } from '../core/format';

/** Post text with clickable @mentions, #hashtags and links. Never uses innerHTML. */
@Component({
  selector: 'app-rich-text',
  imports: [RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `@for (s of parts(); track $index) {
    @switch (s.kind) {
      @case ('mention') {
        <a [routerLink]="['/', s.username]" (click)="$event.stopPropagation()">{{ s.text }}</a>
      }
      @case ('tag') {
        <a routerLink="/explore" [queryParams]="{ q: s.text }" (click)="$event.stopPropagation()">{{ s.text }}</a>
      }
      @case ('url') {
        <a [href]="s.href" target="_blank" rel="noopener noreferrer nofollow" (click)="$event.stopPropagation()">{{
          s.text
        }}</a>
      }
      @default {
        <span>{{ s.text }}</span>
      }
    }
  }`,
  host: { class: 'rich-text' },
})
export class RichText {
  readonly text = input.required<string>();
  protected readonly parts = computed(() => segments(this.text()));
}
