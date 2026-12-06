import { Injectable, signal } from '@angular/core';
import { Post } from '@samec/shared';
import { Subject } from 'rxjs';

/** Opens the "new post" / "reply" dialog from anywhere and announces published posts. */
@Injectable({ providedIn: 'root' })
export class ComposeService {
  readonly open = signal(false);
  readonly replyTo = signal<Post | null>(null);
  /** Every post published through the app (dialog or inline composer). */
  readonly posted = new Subject<Post>();

  compose(replyTo: Post | null = null): void {
    this.replyTo.set(replyTo);
    this.open.set(true);
  }

  close(): void {
    this.open.set(false);
    this.replyTo.set(null);
  }
}
