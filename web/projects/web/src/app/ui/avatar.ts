import { ChangeDetectionStrategy, Component, computed, input } from '@angular/core';
import { RouterLink } from '@angular/router';
import { avatarColor, displayName } from '../core/format';

/** Round avatar with the user's initial on a colour derived from their id. */
@Component({
  selector: 'app-avatar',
  imports: [RouterLink],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @if (link()) {
      <a
        class="avatar"
        [routerLink]="['/', user().username]"
        [style.width.px]="size()"
        [style.height.px]="size()"
        [style.font-size.px]="size() * 0.42"
        [style.background]="color()"
        [attr.aria-label]="user().username + ' profile'"
        (click)="$event.stopPropagation()"
        >{{ initial() }}</a
      >
    } @else {
      <span
        class="avatar"
        [style.width.px]="size()"
        [style.height.px]="size()"
        [style.font-size.px]="size() * 0.42"
        [style.background]="color()"
        >{{ initial() }}</span
      >
    }
  `,
})
export class Avatar {
  readonly user = input.required<{ id: string; username: string; name: string }>();
  readonly size = input(40);
  readonly link = input(true);
  protected readonly color = computed(() => avatarColor(this.user().id));
  protected readonly initial = computed(() => [...displayName(this.user())][0]?.toUpperCase() ?? '?');
}
