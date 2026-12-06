import { Routes } from '@angular/router';
import { authGuard, guestGuard } from '@samec/shared';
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
        title: 'Sign in · Samec',
      },
      {
        path: 'register',
        loadComponent: () => import('./pages/auth').then((m) => m.RegisterPage),
        canActivate: [guestGuard],
        title: 'Create account · Samec',
      },
      {
        path: 'forgot-password',
        loadComponent: () => import('./pages/auth').then((m) => m.ForgotPasswordPage),
        title: 'Forgot password · Samec',
      },
      {
        path: 'reset-password',
        loadComponent: () => import('./pages/auth').then((m) => m.ResetPasswordPage),
        title: 'Reset password · Samec',
      },
      {
        path: 'verify-email',
        loadComponent: () => import('./pages/auth').then((m) => m.VerifyEmailPage),
        title: 'Verify email · Samec',
      },
    ],
  },

  // The app.
  {
    path: '',
    component: Shell,
    canActivate: [authGuard],
    children: [
      { path: 'home', loadComponent: () => import('./pages/home').then((m) => m.HomePage), title: 'Home · Samec' },
      {
        path: 'explore',
        loadComponent: () => import('./pages/explore').then((m) => m.ExplorePage),
        title: 'Explore · Samec',
      },
      {
        path: 'notifications',
        loadComponent: () => import('./pages/notifications').then((m) => m.NotificationsPage),
        title: 'Notifications · Samec',
      },
      {
        path: 'history',
        loadComponent: () => import('./pages/history').then((m) => m.HistoryPage),
        title: 'History · Samec',
      },
      {
        path: 'settings',
        loadComponent: () => import('./pages/settings').then((m) => m.SettingsPage),
        title: 'Settings · Samec',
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
        title: 'Post · Samec',
      },
    ],
  },
  { path: '**', redirectTo: 'home' },
];
