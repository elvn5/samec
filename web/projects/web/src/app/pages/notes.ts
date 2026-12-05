import { DatePipe } from '@angular/common';
import { HttpClient } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { API_BASE, AuthService, Note, apiError } from '@samec/shared';

@Component({
  selector: 'app-notes',
  imports: [ReactiveFormsModule, DatePipe],
  template: `
    @if (auth.user(); as user) {
      @if (!user.emailVerifiedAt) {
        <p class="card row">
          <span
            >Please confirm your email — we sent a link to <b>{{ user.email }}</b>.</span
          >
          <span class="spacer"></span>
          <button class="secondary" (click)="resend()" [disabled]="resent()">{{ resent() ? 'Sent' : 'Resend' }}</button>
        </p>
      }
    }

    <form class="card stack" [formGroup]="form" (ngSubmit)="create()">
      <h2>New note</h2>
      <input placeholder="Title" formControlName="title" />
      <textarea placeholder="Text" formControlName="body"></textarea>
      @if (error()) {
        <p class="error">{{ error() }}</p>
      }
      <div class="row"><button type="submit" [disabled]="form.invalid">Add</button></div>
    </form>

    <h2>My notes</h2>
    <div class="stack">
      @for (n of notes(); track n.id) {
        <article class="card note">
          <div class="row">
            <h3>{{ n.title }}</h3>
            <span class="spacer"></span>
            <span class="muted">{{ n.createdAt | date: 'short' }}</span>
            <button class="link" (click)="remove(n)">Delete</button>
          </div>
          @if (n.body) {
            <p>{{ n.body }}</p>
          }
        </article>
      } @empty {
        <p class="muted">No notes yet.</p>
      }
    </div>
  `,
})
export class NotesPage {
  protected readonly auth = inject(AuthService);
  private readonly http = inject(HttpClient);
  private readonly api = inject(API_BASE);
  readonly notes = signal<Note[]>([]);
  readonly error = signal('');
  readonly resent = signal(false);
  readonly form = inject(FormBuilder).nonNullable.group({
    title: ['', [Validators.required, Validators.maxLength(200)]],
    body: [''],
  });

  constructor() {
    this.http.get<Note[]>(`${this.api}/notes`).subscribe((n) => this.notes.set(n));
    this.auth.refreshUser().subscribe();
  }

  create(): void {
    this.error.set('');
    this.http.post<Note>(`${this.api}/notes`, this.form.getRawValue()).subscribe({
      next: (n) => {
        this.notes.update((list) => [n, ...list]);
        this.form.reset();
      },
      error: (e) => this.error.set(apiError(e)),
    });
  }

  remove(note: Note): void {
    this.http
      .delete(`${this.api}/notes/${note.id}`)
      .subscribe(() => this.notes.update((list) => list.filter((n) => n.id !== note.id)));
  }

  resend(): void {
    this.http.post(`${this.api}/auth/resend-verification`, {}).subscribe(() => this.resent.set(true));
  }
}
