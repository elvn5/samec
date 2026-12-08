import { Component, ElementRef, computed, effect, inject, input, signal, untracked, viewChild } from '@angular/core';
import { AdminColumn, AdminTable, Row, apiError } from '@erkek/shared';
import { AdminApi, InputKind, formatCell, inputKind, toApiValue } from '../admin-api';

interface Editing {
  mode: 'create' | 'edit';
  id: string;
  original: Row;
  values: Row;
}

@Component({
  selector: 'adm-table',
  template: `
    <div class="row">
      <h1>{{ table() }}</h1>
      <span class="spacer"></span>
      <input placeholder="Search…" [value]="q()" (keyup.enter)="search($any($event.target).value)" />
      @if (meta()?.primaryKey) {
        <button (click)="openCreate()">+ New row</button>
      }
    </div>
    @if (error()) {
      <p class="error">{{ error() }}</p>
    }

    <div class="card table-wrap">
      <table>
        <thead>
          <tr>
            @for (c of visibleColumns(); track c.name) {
              <th class="sortable" (click)="sortBy(c.name)">
                {{ c.name }}{{ sort() === c.name ? (order() === 'asc' ? ' ▲' : ' ▼') : '' }}
                <div class="muted">{{ c.type }}</div>
              </th>
            }
            <th></th>
          </tr>
        </thead>
        <tbody>
          @for (r of rows(); track $index) {
            <tr>
              @for (c of visibleColumns(); track c.name) {
                <td class="cell" [class.null]="r[c.name] === null || r[c.name] === undefined" [title]="cell(r[c.name])">
                  {{ cell(r[c.name]) }}
                </td>
              }
              <td>
                @if (meta()?.primaryKey) {
                  <div class="row">
                    <button class="link" (click)="openEdit(r)">Edit</button>
                    <button class="link" (click)="remove(r)">Delete</button>
                    @if (table() === 'users' && r['telegram_chat_id']) {
                      <button class="link" (click)="message(r)">Message</button>
                    }
                  </div>
                }
              </td>
            </tr>
          } @empty {
            <tr>
              <td [attr.colspan]="visibleColumns().length + 1" class="muted">No rows</td>
            </tr>
          }
        </tbody>
      </table>
    </div>

    <div class="row" style="margin-top: 12px">
      <button class="secondary" [disabled]="page() <= 1" (click)="go(page() - 1)">← Prev</button>
      <span class="muted">Page {{ page() }} of {{ pages() }} · {{ total() }} rows</span>
      <button class="secondary" [disabled]="page() >= pages()" (click)="go(page() + 1)">Next →</button>
    </div>

    <dialog #dlg (close)="editing.set(null)">
      @if (editing(); as e) {
        <form class="stack" (submit)="save($event)">
          <h3>{{ e.mode === 'create' ? 'New row' : 'Edit row ' + e.id }}</h3>
          @for (c of editableColumns(); track c.name) {
            <label [for]="'f-' + c.name">
              <span
                >{{ c.name }}
                <small class="muted"
                  >{{ c.type }}{{ c.nullable ? ' · nullable' : '' }}{{ c.hasDefault ? ' · has default' : '' }}</small
                ></span
              >
              @switch (kind(c)) {
                @case ('checkbox') {
                  <input
                    [id]="'f-' + c.name"
                    type="checkbox"
                    [checked]="!!e.values[c.name]"
                    (change)="setValue(c.name, $any($event.target).checked)"
                  />
                }
                @case ('enum') {
                  <select [id]="'f-' + c.name" (change)="setValue(c.name, $any($event.target).value)">
                    @if (c.nullable || e.mode === 'create') {
                      <option value="" [selected]="!e.values[c.name]">—</option>
                    }
                    @for (v of c.enumValues; track v) {
                      <option [value]="v" [selected]="e.values[c.name] === v">{{ v }}</option>
                    }
                  </select>
                }
                @case ('textarea') {
                  <textarea
                    [id]="'f-' + c.name"
                    [value]="str(e.values[c.name])"
                    (input)="setValue(c.name, $any($event.target).value)"
                  ></textarea>
                }
                @case ('json') {
                  <textarea
                    [id]="'f-' + c.name"
                    [value]="str(e.values[c.name])"
                    (input)="setValue(c.name, $any($event.target).value)"
                  ></textarea>
                }
                @default {
                  <input
                    [id]="'f-' + c.name"
                    [value]="str(e.values[c.name])"
                    [placeholder]="kind(c) === 'datetime' ? '2026-01-31T12:00:00Z' : ''"
                    (input)="setValue(c.name, $any($event.target).value)"
                  />
                }
              }
            </label>
          }
          @if (table() === 'users') {
            <label>
              <span
                >password
                <small class="muted">{{
                  e.mode === 'edit' ? 'leave empty to keep the current one' : 'required'
                }}</small></span
              >
              <input
                id="f-password"
                type="password"
                autocomplete="new-password"
                (input)="setValue('password', $any($event.target).value)"
              />
            </label>
          }
          @if (dialogError()) {
            <p class="error">{{ dialogError() }}</p>
          }
          <div class="row">
            <button type="submit">Save</button>
            <button type="button" class="secondary" (click)="dlg.close()">Cancel</button>
          </div>
        </form>
      }
    </dialog>
  `,
})
export class TablePage {
  private readonly api = inject(AdminApi);
  private readonly dialog = viewChild.required<ElementRef<HTMLDialogElement>>('dlg');

  /** Bound from the :table route parameter. */
  readonly table = input.required<string>();

  readonly meta = signal<AdminTable | null>(null);
  readonly rows = signal<Row[]>([]);
  readonly total = signal(0);
  readonly page = signal(1);
  readonly limit = signal(50);
  readonly sort = signal('');
  readonly order = signal<'asc' | 'desc'>('desc');
  readonly q = signal('');
  readonly error = signal('');
  readonly dialogError = signal('');
  readonly editing = signal<Editing | null>(null);

  readonly pages = computed(() => Math.max(1, Math.ceil(this.total() / this.limit())));
  readonly visibleColumns = computed(() => this.meta()?.columns.filter((c) => !c.hidden) ?? []);
  readonly editableColumns = computed(() => this.visibleColumns().filter((c) => !c.readOnly));

  protected readonly cell = formatCell;
  protected readonly kind: (c: AdminColumn) => InputKind = inputKind;

  constructor() {
    // Reset state whenever the route switches to another table.
    effect(() => {
      const name = this.table();
      untracked(() => {
        this.meta.set(null);
        this.rows.set([]);
        this.page.set(1);
        this.sort.set('');
        this.q.set('');
        this.error.set('');
        this.api.table(name).subscribe({
          next: (t) => {
            this.meta.set(t);
            this.load();
          },
          error: (e) => this.error.set(apiError(e)),
        });
      });
    });
  }

  load(): void {
    this.api
      .rows(this.table(), {
        page: this.page(),
        limit: this.limit(),
        sort: this.sort() || undefined,
        order: this.order(),
        q: this.q() || undefined,
      })
      .subscribe({
        next: (p) => {
          this.rows.set(p.rows);
          this.total.set(p.total);
        },
        error: (e) => this.error.set(apiError(e)),
      });
  }

  go(page: number): void {
    this.page.set(page);
    this.load();
  }

  search(q: string): void {
    this.q.set(q.trim());
    this.go(1);
  }

  sortBy(col: string): void {
    if (this.sort() === col) {
      this.order.set(this.order() === 'asc' ? 'desc' : 'asc');
    } else {
      this.sort.set(col);
      this.order.set('asc');
    }
    this.go(1);
  }

  str(v: unknown): string {
    if (v === null || v === undefined) return '';
    return typeof v === 'object' ? JSON.stringify(v, null, 2) : String(v);
  }

  setValue(col: string, v: unknown): void {
    const e = this.editing();
    if (e) this.editing.set({ ...e, values: { ...e.values, [col]: v } });
  }

  openCreate(): void {
    this.dialogError.set('');
    this.editing.set({ mode: 'create', id: '', original: {}, values: {} });
    this.dialog().nativeElement.showModal();
  }

  openEdit(r: Row): void {
    const pk = this.meta()!.primaryKey;
    this.dialogError.set('');
    this.editing.set({ mode: 'edit', id: String(r[pk]), original: r, values: { ...r } });
    this.dialog().nativeElement.showModal();
  }

  save(ev: Event): void {
    ev.preventDefault();
    const e = this.editing();
    if (!e) return;

    const payload: Row = {};
    for (const c of this.editableColumns()) {
      if (!(c.name in e.values)) continue;
      const v = e.values[c.name];
      if (e.mode === 'edit' && this.str(v) === this.str(e.original[c.name])) continue;
      if (e.mode === 'create' && (v === '' || v === undefined) && c.hasDefault) continue;
      payload[c.name] = toApiValue(c, v);
    }
    if (typeof e.values['password'] === 'string' && e.values['password'] !== '') {
      payload['password'] = e.values['password'];
    }

    const req =
      e.mode === 'create' ? this.api.insert(this.table(), payload) : this.api.update(this.table(), e.id, payload);
    req.subscribe({
      next: () => {
        this.dialog().nativeElement.close();
        this.load();
      },
      error: (err) => this.dialogError.set(apiError(err)),
    });
  }

  remove(r: Row): void {
    const id = String(r[this.meta()!.primaryKey]);
    if (!confirm(`Delete row ${id} from ${this.table()}? This cannot be undone.`)) return;
    this.api.delete(this.table(), id).subscribe({
      next: () => this.load(),
      error: (e) => this.error.set(apiError(e)),
    });
  }

  message(r: Row): void {
    const text = prompt(`Telegram message to ${String(r['email'])}:`);
    if (!text) return;
    this.api.notifyUser(String(r['id']), text).subscribe({
      next: () => alert('Sent'),
      error: (e) => this.error.set(apiError(e)),
    });
  }
}
