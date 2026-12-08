import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { NavigationEnd, Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { AuthService } from '@erkek/shared';
import { MenuItem } from 'primeng/api';
import { Menu } from 'primeng/menu';
import { Tooltip } from 'primeng/tooltip';
import { filter, map } from 'rxjs';
import { ComposeService } from '../core/compose.service';
import { displayName } from '../core/format';
import { UnreadService } from '../core/unread.service';
import { Avatar } from '../ui/avatar';
import { ComposeDialog } from '../ui/compose-dialog';
import { RightRail } from './right-rail';

interface NavItem {
  label: string;
  icon: string;
  link: string;
  exact?: boolean;
}

/** Three-column app frame: navigation, the page, and the "What's happening" rail. */
@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive, Avatar, Menu, Tooltip, ComposeDialog, RightRail],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <div class="shell" [class.shell-wide]="wide()">
      <header class="nav">
        <div class="nav-inner">
          <a routerLink="/home" class="nav-logo" aria-label="Erkek home">
            <svg viewBox="0 0 32 32" width="30" height="30" aria-hidden="true">
              <path
                fill="currentColor"
                d="M22.6 6.4C20.8 5.2 18.6 4.6 16.2 4.6c-5 0-8.6 2.7-8.6 6.7 0 3.6 2.6 5.3 7.3 6.4l2.3.5c2.8.6 3.9 1.4 3.9 2.9 0 1.8-1.9 3-4.8 3-3 0-5.4-1.2-7.2-3.2l-2.6 3c2.2 2.4 5.6 3.8 9.6 3.8 5.6 0 9.2-2.8 9.2-7.1 0-3.6-2.4-5.5-7.4-6.5l-2.4-.5c-2.4-.5-3.4-1.2-3.4-2.5 0-1.6 1.6-2.6 4-2.6 2 0 3.7.6 5.3 1.8z"
              />
            </svg>
          </a>
          <nav class="nav-links" aria-label="Primary">
            @for (item of nav(); track item.link) {
              <a
                class="nav-link"
                [routerLink]="item.link"
                routerLinkActive="active"
                [routerLinkActiveOptions]="{ exact: !!item.exact }"
                [pTooltip]="item.label"
                tooltipPosition="right"
                tooltipStyleClass="nav-tooltip"
              >
                <span class="nav-icon">
                  <i [class]="item.icon"></i>
                  @if (item.link === '/notifications' && unread.count() > 0) {
                    <span class="nav-badge">{{ unread.count() > 99 ? '99+' : unread.count() }}</span>
                  }
                </span>
                <span class="nav-label">{{ item.label }}</span>
              </a>
            }
          </nav>
          <button type="button" class="nav-post" (click)="compose.compose()" aria-label="Post">
            <span class="nav-post-label">Post</span>
            <i class="pi pi-pen-to-square nav-post-icon"></i>
          </button>
          <span class="spacer"></span>
          @if (auth.user(); as me) {
            <button type="button" class="nav-account" (click)="account.toggle($event)" aria-label="Account menu">
              <app-avatar [user]="me" [link]="false" />
              <span class="nav-account-text">
                <b class="ellipsis">{{ name(me) }}</b>
                <span class="muted ellipsis">&#64;{{ me.username }}</span>
              </span>
              <i class="pi pi-ellipsis-h nav-account-more"></i>
            </button>
          }
          <p-menu #account [model]="accountMenu()" [popup]="true" appendTo="body" />
        </div>
      </header>

      <main class="column">
        <router-outlet />
      </main>

      @if (!wide()) {
        <app-right-rail class="rail" />
      }

      <!-- phones -->
      <button type="button" class="fab" (click)="compose.compose()" aria-label="Post">
        <i class="pi pi-plus"></i>
      </button>
      <nav class="tabbar" aria-label="Primary">
        @for (item of nav(); track item.link) {
          @if (item.link !== '/settings') {
            <a class="tabbar-link" [routerLink]="item.link" routerLinkActive="active" [attr.aria-label]="item.label">
              <i [class]="item.icon"></i>
              @if (item.link === '/notifications' && unread.count() > 0) {
                <span class="nav-badge">{{ unread.count() > 99 ? '99+' : unread.count() }}</span>
              }
            </a>
          }
        }
      </nav>
    </div>
    <app-compose-dialog />
  `,
})
export class Shell {
  protected readonly auth = inject(AuthService);
  protected readonly compose = inject(ComposeService);
  protected readonly unread = inject(UnreadService);
  private readonly router = inject(Router);
  protected name = displayName;

  private readonly url = toSignal(
    this.router.events.pipe(
      filter((e) => e instanceof NavigationEnd),
      map((e) => e.urlAfterRedirects),
    ),
    { initialValue: this.router.url },
  );
  /** Settings use the right column for their detail pane. */
  protected readonly wide = computed(() => this.url().startsWith('/settings'));

  protected readonly nav = computed<NavItem[]>(() => [
    { label: 'Home', icon: 'pi pi-home', link: '/home' },
    { label: 'Explore', icon: 'pi pi-search', link: '/explore' },
    { label: 'Notifications', icon: 'pi pi-bell', link: '/notifications' },
    { label: 'History', icon: 'pi pi-history', link: '/history' },
    { label: 'Profile', icon: 'pi pi-user', link: '/' + (this.auth.user()?.username ?? ''), exact: false },
    { label: 'Settings', icon: 'pi pi-cog', link: '/settings' },
  ]);

  protected readonly accountMenu = computed<MenuItem[]>(() => [
    { label: `Log out @${this.auth.user()?.username ?? ''}`, command: () => this.logout() },
  ]);

  constructor() {
    this.unread.start(inject(DestroyRef));
  }

  private logout(): void {
    this.auth.logout();
    this.router.navigate(['/login']);
  }
}
