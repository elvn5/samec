import { Routes } from '@angular/router';
import { authGuard, guestGuard } from '@erkek/shared';
import { AuthLayout } from './layout/auth-layout';
import { Shell } from './layout/shell';

export const routes: Routes = [
  { path: '', pathMatch: 'full', redirectTo: 'home' },
  // Signed-out pages.
  {
    path: '',
    component: AuthLayout,
    children: [
      {
        path: 'login',
        loadComponent: () => import('./pages/auth').then((m) => m.LoginPage),
        canActivate: [guestGuard],
        title: 'Sign in · Erkek',
      },
      {
        path: 'register',
        loadComponent: () => import('./pages/auth').then((m) => m.RegisterPage),
        canActivate: [guestGuard],
        title: 'Create account · Erkek',
      },
      {
        path: 'forgot-password',
        loadComponent: () => import('./pages/auth').then((m) => m.ForgotPasswordPage),
        title: 'Forgot password · Erkek',
      },
      {
        path: 'reset-password',
        loadComponent: () => import('./pages/auth').then((m) => m.ResetPasswordPage),
        title: 'Reset password · Erkek',
      },
      {
        path: 'verify-email',
        loadComponent: () => import('./pages/auth').then((m) => m.VerifyEmailPage),
        title: 'Verify email · Erkek',
      },
    ],
  },

  // The app.
  {
    path: '',
    component: Shell,
    canActivate: [authGuard],
    children: [
      { path: 'home', loadComponent: () => import('./pages/home').then((m) => m.HomePage), title: 'Home · Erkek' },
      {
        path: 'explore',
        loadComponent: () => import('./pages/explore').then((m) => m.ExplorePage),
        title: 'Explore · Erkek',
      },
      {
        path: 'notifications',
        loadComponent: () => import('./pages/notifications').then((m) => m.NotificationsPage),
        title: 'Notifications · Erkek',
      },
      {
        path: 'history',
        loadComponent: () => import('./pages/history').then((m) => m.HistoryPage),
        title: 'History · Erkek',
      },
      {
        path: 'settings',
        loadComponent: () => import('./pages/settings').then((m) => m.SettingsPage),
        title: 'Settings · Erkek',
        children: [
          { path: '', pathMatch: 'full', redirectTo: 'account' },
          { path: 'account', loadComponent: () => import('./pages/settings').then((m) => m.AccountSettings) },
          { path: 'password', loadComponent: () => import('./pages/settings').then((m) => m.PasswordSettings) },
          { path: 'devices', loadComponent: () => import('./pages/settings').then((m) => m.DevicesSettings) },
          { path: 'telegram', loadComponent: () => import('./pages/settings').then((m) => m.TelegramSettings) },
          { path: 'display', loadComponent: () => import('./pages/settings').then((m) => m.DisplaySettings) },
        ],
      },
      // Profiles and posts live at the root, like /alice and /alice/status/<id>.
      {
        path: ':username',
        loadComponent: () => import('./pages/profile').then((m) => m.ProfilePage),
        data: { tab: 'posts' },
      },
      {
        path: ':username/with_replies',
        loadComponent: () => import('./pages/profile').then((m) => m.ProfilePage),
        data: { tab: 'replies' },
      },
      {
        path: ':username/likes',
        loadComponent: () => import('./pages/profile').then((m) => m.ProfilePage),
        data: { tab: 'likes' },
      },
      {
        path: ':username/followers',
        loadComponent: () => import('./pages/follows').then((m) => m.FollowsPage),
        data: { direction: 'followers' },
      },
      {
        path: ':username/following',
        loadComponent: () => import('./pages/follows').then((m) => m.FollowsPage),
        data: { direction: 'following' },
      },
      {
        path: ':username/status/:id',
        loadComponent: () => import('./pages/post-detail').then((m) => m.PostDetailPage),
        title: 'Post · Erkek',
      },
    ],
  },
  { path: '**', redirectTo: 'home' },
];
