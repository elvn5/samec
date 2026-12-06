import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { Dialog } from 'primeng/dialog';
import { ComposeService } from '../core/compose.service';
import { displayName, relativeTime } from '../core/format';
import { Avatar } from './avatar';
import { Composer } from './composer';
import { RichText } from './rich-text';

/** Modal composer opened by the "Post" button and by reply buttons. */
@Component({
  selector: 'app-compose-dialog',
  imports: [Dialog, Composer, Avatar, RichText],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <p-dialog
      [visible]="compose.open()"
      (visibleChange)="!$event && compose.close()"
      [modal]="true"
      [dismissableMask]="true"
      [draggable]="false"
      [resizable]="false"
      [closeOnEscape]="true"
      position="top"
      styleClass="compose-dialog"
      [header]="compose.replyTo() ? 'Reply' : ''"
    >
      @if (compose.open()) {
        @if (compose.replyTo(); as parent) {
          <div class="compose-parent">
            <div class="post-gutter">
              <app-avatar [user]="parent.author" [link]="false" />
              <div class="thread-line"></div>
            </div>
            <div class="post-main">
              <div class="post-head">
                <span class="post-name">{{ name(parent.author) }}</span>
                <span class="post-handle">&#64;{{ parent.author.username }}</span>
                <span class="muted">· {{ time(parent.createdAt) }}</span>
              </div>
              <div class="post-text"><app-rich-text [text]="parent.body" /></div>
              <div class="post-replying">
                Replying to <span class="accent">&#64;{{ parent.author.username }}</span>
              </div>
            </div>
          </div>
        }
        <app-composer [replyTo]="compose.replyTo()" [autofocus]="true" (posted)="compose.close()" />
      }
    </p-dialog>
  `,
})
export class ComposeDialog {
  protected readonly compose = inject(ComposeService);
  protected name = displayName;
  protected time = relativeTime;
}
