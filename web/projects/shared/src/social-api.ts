import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { API_BASE } from './config';
import {
  FeedPage,
  NotificationPage,
  Post,
  PostDetail,
  Profile,
  Trend,
  UpdateMeRequest,
  User,
  UserPage,
  UserSummary,
} from './models';

export type HomeTab = 'for_you' | 'following';
export type ProfileTab = 'posts' | 'replies' | 'likes';

/** Typed client for the social endpoints (posts, people, explore, notifications, history). */
@Injectable({ providedIn: 'root' })
export class SocialApi {
  private readonly http = inject(HttpClient);
  private readonly base = inject(API_BASE);

  // ---- posts ----
  feed(tab: HomeTab, cursor?: string | null): Observable<FeedPage> {
    return this.http.get<FeedPage>(`${this.base}/feed`, { params: page({ tab }, cursor) });
  }
  createPost(body: string, replyToId?: string | null): Observable<Post> {
    return this.http.post<Post>(`${this.base}/posts`, { body, replyToId: replyToId ?? null });
  }
  post(id: string): Observable<PostDetail> {
    return this.http.get<PostDetail>(`${this.base}/posts/${enc(id)}`);
  }
  deletePost(id: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/posts/${enc(id)}`);
  }
  replies(id: string, cursor?: string | null): Observable<FeedPage> {
    return this.http.get<FeedPage>(`${this.base}/posts/${enc(id)}/replies`, { params: page({}, cursor) });
  }
  like(id: string, on: boolean): Observable<Post> {
    const url = `${this.base}/posts/${enc(id)}/like`;
    return on ? this.http.put<Post>(url, null) : this.http.delete<Post>(url);
  }
  repost(id: string, on: boolean): Observable<Post> {
    const url = `${this.base}/posts/${enc(id)}/repost`;
    return on ? this.http.put<Post>(url, null) : this.http.delete<Post>(url);
  }

  // ---- people ----
  profile(username: string): Observable<Profile> {
    return this.http.get<Profile>(`${this.base}/users/${enc(username)}`);
  }
  userPosts(username: string, tab: ProfileTab, cursor?: string | null): Observable<FeedPage> {
    return this.http.get<FeedPage>(`${this.base}/users/${enc(username)}/posts`, { params: page({ tab }, cursor) });
  }
  follows(username: string, direction: 'followers' | 'following', cursor?: string | null): Observable<UserPage> {
    return this.http.get<UserPage>(`${this.base}/users/${enc(username)}/${direction}`, { params: page({}, cursor) });
  }
  follow(username: string, on: boolean): Observable<Profile> {
    const url = `${this.base}/users/${enc(username)}/follow`;
    return on ? this.http.put<Profile>(url, null) : this.http.delete<Profile>(url);
  }
  updateMe(patch: UpdateMeRequest): Observable<User> {
    return this.http.patch<User>(`${this.base}/me`, patch);
  }

  // ---- explore ----
  searchPosts(q: string, cursor?: string | null): Observable<FeedPage> {
    return this.http.get<FeedPage>(`${this.base}/search/posts`, { params: page({ q }, cursor) });
  }
  searchUsers(q: string): Observable<UserSummary[]> {
    return this.http.get<UserSummary[]>(`${this.base}/search/users`, { params: { q } });
  }
  trends(): Observable<Trend[]> {
    return this.http.get<Trend[]>(`${this.base}/explore/trends`);
  }
  whoToFollow(): Observable<UserSummary[]> {
    return this.http.get<UserSummary[]>(`${this.base}/explore/who-to-follow`);
  }

  // ---- notifications ----
  notifications(filter: 'all' | 'mentions', cursor?: string | null): Observable<NotificationPage> {
    return this.http.get<NotificationPage>(`${this.base}/notifications`, { params: page({ filter }, cursor) });
  }
  unreadCount(): Observable<{ count: number }> {
    return this.http.get<{ count: number }>(`${this.base}/notifications/unread-count`);
  }
  markNotificationsRead(): Observable<void> {
    return this.http.post<void>(`${this.base}/notifications/read`, null);
  }

  // ---- history ----
  history(cursor?: string | null): Observable<FeedPage> {
    return this.http.get<FeedPage>(`${this.base}/me/history`, { params: page({}, cursor) });
  }
  recordView(postId: string): Observable<void> {
    return this.http.put<void>(`${this.base}/me/history/${enc(postId)}`, null);
  }
  removeFromHistory(postId: string): Observable<void> {
    return this.http.delete<void>(`${this.base}/me/history/${enc(postId)}`);
  }
  clearHistory(): Observable<void> {
    return this.http.delete<void>(`${this.base}/me/history`);
  }
}

function enc(s: string): string {
  return encodeURIComponent(s);
}

function page(params: Record<string, string>, cursor?: string | null): HttpParams {
  let p = new HttpParams({ fromObject: params });
  if (cursor) p = p.set('cursor', cursor);
  return p;
}
