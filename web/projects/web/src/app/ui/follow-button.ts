import { ChangeDetectionStrategy, Component, input, output, signal } from '@angular/core';

/** "Follow" (inverse pill) / "Following" (outlined) that turns into a red "Unfollow" on hover. */
@Component({
  selector: 'app-follow-button',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <button
      type="button"
      class="pill-btn"
      [class.pill-inverse]="!following()"
      [class.pill-following]="following()"
      [disabled]="busy()"
      (mouseenter)="hover.set(true)"
      (mouseleave)="hover.set(false)"
      (click)="$event.stopPropagation(); toggled.emit()"
    >
      {{ following() ? (hover() ? 'Unfollow' : 'Following') : 'Follow' }}
    </button>
  `,
})
export class FollowButton {
  readonly following = input.required<boolean>();
  readonly busy = input(false);
  readonly toggled = output<void>();
  protected readonly hover = signal(false);
}
