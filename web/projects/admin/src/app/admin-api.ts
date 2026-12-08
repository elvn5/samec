import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject, signal } from '@angular/core';
import { Observable, tap } from 'rxjs';
import { API_BASE, AdminColumn, AdminTable, Row, RowsPage, Stats } from '@erkek/shared';

export interface RowsQuery {
  page: number;
  limit: number;
  sort?: string;
  order?: 'asc' | 'desc';
  q?: string;
}

@Injectable({ providedIn: 'root' })
export class AdminApi {
  private readonly http = inject(HttpClient);
  private readonly base = `${inject(API_BASE)}/admin`;

  /** Cached table list for the sidebar. */
  readonly tables = signal<AdminTable[]>([]);

  loadTables(): Observable<AdminTable[]> {
    return this.http.get<AdminTable[]>(`${this.base}/tables`).pipe(tap((t) => this.tables.set(t)));
  }

  stats(): Observable<Stats> {
    return this.http.get<Stats>(`${this.base}/stats`);
  }

  table(name: string): Observable<AdminTable> {
    return this.http.get<AdminTable>(`${this.base}/tables/${encodeURIComponent(name)}`);
  }

  rows(table: string, q: RowsQuery): Observable<RowsPage> {
    let params = new HttpParams().set('page', q.page).set('limit', q.limit);
    if (q.sort) params = params.set('sort', q.sort).set('order', q.order ?? 'asc');
    if (q.q) params = params.set('q', q.q);
    return this.http.get<RowsPage>(`${this.base}/tables/${encodeURIComponent(table)}/rows`, { params });
  }

  insert(table: string, values: Row): Observable<Row> {
    return this.http.post<Row>(`${this.base}/tables/${encodeURIComponent(table)}/rows`, values);
  }

  update(table: string, id: string, values: Row): Observable<Row> {
    return this.http.patch<Row>(
      `${this.base}/tables/${encodeURIComponent(table)}/rows/${encodeURIComponent(id)}`,
      values,
    );
  }

  delete(table: string, id: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/tables/${encodeURIComponent(table)}/rows/${encodeURIComponent(id)}`);
  }

  notifyUser(userId: string, text: string): Observable<void> {
    return this.http.post<void>(`${this.base}/users/${encodeURIComponent(userId)}/notify`, { text });
  }
}

/** Renders a cell value for the grid. */
export function formatCell(v: unknown): string {
  if (v === null || v === undefined) return 'NULL';
  if (typeof v === 'object') return JSON.stringify(v);
  return String(v);
}

export type InputKind = 'checkbox' | 'number' | 'datetime' | 'json' | 'enum' | 'textarea' | 'text';

export function inputKind(c: AdminColumn): InputKind {
  if (c.enumValues?.length) return 'enum';
  const t = c.type.toLowerCase();
  if (t === 'boolean') return 'checkbox';
  if (/^(smallint|integer|bigint|numeric|real|double precision)/.test(t)) return 'number';
  if (t.startsWith('timestamp') || t === 'date') return 'datetime';
  if (t === 'json' || t === 'jsonb' || t.endsWith('[]')) return 'json';
  if (t === 'text') return 'textarea';
  return 'text';
}

/** Converts form strings into JSON values the API casts with ::text::<type>. */
export function toApiValue(c: AdminColumn, raw: unknown): unknown {
  if (raw === null || raw === undefined) return null;
  const kind = inputKind(c);
  if (kind === 'checkbox') return Boolean(raw);
  const s = String(raw);
  if (s === '' && c.nullable) return null;
  return s;
}
