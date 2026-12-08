import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  afterNextRender,
  computed,
  inject,
  input,
  output,
  signal,
  viewChild,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import { AuthService, Post, SocialApi, apiError } from '@erkek/shared';
import { MessageService } from 'primeng/api';
import { Button } from 'primeng/button';
import { ComposeService } from '../core/compose.service';
import { Avatar } from './avatar';

const MAX = 280;
const RING = 2 * Math.PI * 9;

/** "What is happening?!" box with the character ring; used inline and in the compose dialog. */
@Component({
  selector: 'app-composer',
  imports: [FormsModule, Avatar, Button],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="composer" [class.composer-compact]="compact()">
      @if (auth.user(); as me) {
        <app-avatar [user]="me" [link]="false" />
      }
      <div class="composer-main">
        <textarea
          #box
          class="composer-input"
          rows="1"
          [placeholder]="placeholder()"
          [(ngModel)]="text"
          (input)="autosize()"
          (keydown.control.enter)="submit()"
          (keydown.meta.enter)="submit()"
          [attr.aria-label]="placeholder()"
        ></textarea>
        <div class="composer-bar">
          <span class="spacer"></span>
          @if (length() > 0) {
            <span class="ring" [class.warn]="left() <= 20" [class.over]="left() < 0">
              @if (left() <= 20) {
                <span class="ring-left">{{ left() }}</span>
              }
              <svg viewBox="0 0 20 20" width="20" height="20" aria-hidden="true">
                <circle cx="10" cy="10" r="9" class="ring-track" />
                <circle
                  cx="10"
                  cy="10"
                  r="9"
                  class="ring-fill"
                  [attr.stroke-dasharray]="ring"
                  [attr.stroke-dashoffset]="offset()"
                />
              </svg>
            </span>
          }
          <p-button
            [label]="replyTo() ? 'Reply' : 'Post'"
            [disabled]="!canPost()"
            [loading]="busy()"
            (onClick)="submit()"
          />
        </div>
      </div>
    </div>
  `,
})
export class Composer {
  protected readonly auth = inject(AuthService);
  private readonly api = inject(SocialApi);
  private readonly compose = inject(ComposeService);
  private readonly toast = inject(MessageService);

  readonly replyTo = input<Post | null>(null);
  readonly compact = input(false);
  readonly autofocus = input(false);
  readonly posted = output<Post>();

  protected readonly ring = RING;
  protected readonly value = signal('');
  protected readonly busy = signal(false);
  protected readonly length = computed(() => [...this.value().trim()].length);
  protected readonly left = computed(() => MAX - [...this.value()].length);
  protected readonly canPost = computed(() => this.length() > 0 && this.left() >= 0 && !this.busy());
  protected readonly offset = computed(() => RING * (1 - Math.min(1, [...this.value()].length / MAX)));
  protected readonly placeholder = computed(() => (this.replyTo() ? 'Post your reply' : 'What is happening?!'));
  private readonly box = viewChild.required<ElementRef<HTMLTextAreaElement>>('box');

  constructor() {
    afterNextRender(() => {
      if (this.autofocus()) this.box().nativeElement.focus();
    });
  }

  protected get text(): string {
    return this.value();
  }
  protected set text(v: string) {
    this.value.set(v);
  }

  protected autosize(): void {
    const el = this.box().nativeElement;
    el.style.height = 'auto';
    el.style.height = `${el.scrollHeight}px`;
  }

  protected submit(): void {
    if (!this.canPost()) return;
    this.busy.set(true);
    this.api.createPost(this.value(), this.replyTo()?.id).subscribe({
      next: (post) => {
        this.busy.set(false);
        this.value.set('');
        queueMicrotask(() => this.autosize());
        this.posted.emit(post);
        this.compose.posted.next(post);
        this.toast.add({
          severity: 'info',
          summary: post.replyToId ? 'Your reply was sent.' : 'Your post was sent.',
          life: 2500,
        });
      },
      error: (err) => {
        this.busy.set(false);
        this.toast.add({ severity: 'error', summary: apiError(err), life: 4000 });
      },
    });
  }
}
