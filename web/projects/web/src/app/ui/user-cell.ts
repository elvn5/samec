import { ChangeDetectionStrategy, Component, inject, input, linkedSignal } from '@angular/core';
import { Router, RouterLink } from '@angular/router';
import { AuthService, SocialApi, UserSummary, apiError } from '@samec/shared';
import { MessageService } from 'primeng/api';
import { displayName } from '../core/format';
import { Avatar } from './avatar';
import { FollowButton } from './follow-button';

/** A person in a list (search, followers, who to follow) with a Follow button. */
@Component({
  selector: 'app-user-cell',
  imports: [RouterLink, Avatar, FollowButton],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    @let u = state();
    <div class="user-cell" (click)="open()" (keydown.enter)="open()" tabindex="0" role="link">
      <app-avatar [user]="u" />
      <div class="grow">
        <div class="row-tight">
          <div class="grow ellipsis">
            <a class="post-name" [routerLink]="['/', u.username]" (click)="$event.stopPropagation()">{{ name(u) }}</a>
            <div class="post-handle">
              &#64;{{ u.username }}
              @if (u.followsYou) {
                <span class="follows-you">Follows you</span>
              }
            </div>
          </div>
          @if (u.id !== auth.user()?.id) {
            <app-follow-button [following]="u.following" [busy]="busy()" (toggled)="toggle()" />
          }
        </div>
        @if (showBio() && u.bio) {
          <div class="user-cell-bio">{{ u.bio }}</div>
        }
      </div>
    </div>
  `,
})
export class UserCell {
  protected readonly auth = inject(AuthService);
  private readonly api = inject(SocialApi);
  private readonly router = inject(Router);
  private readonly toast = inject(MessageService);

  readonly user = input.required<UserSummary>();
  readonly showBio = input(true);
  protected readonly state = linkedSignal(() => this.user());
  protected readonly busy = linkedSignal(() => (this.user(), false));
  protected name = displayName;

  protected open(): void {
    this.router.navigate(['/', this.state().username]);
  }

  protected toggle(): void {
    const u = this.state();
    this.busy.set(true);
    this.api.follow(u.username, !u.following).subscribe({
      next: (p) => {
        this.state.set({ ...u, following: p.following });
        this.busy.set(false);
      },
      error: (err) => {
        this.busy.set(false);
        this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 });
      },
    });
  }
}
