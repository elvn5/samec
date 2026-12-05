import { Routes } from '@angular/router';
import { authGuard, guestGuard } from '@samec/shared';

export const routes: Routes = [
  {
    path: '',
    loadComponent: () => import('./pages/notes').then((m) => m.NotesPage),
    canActivate: [authGuard],
    title: 'Notes',
  },
  {
    path: 'profile',
    loadComponent: () => import('./pages/profile').then((m) => m.ProfilePage),
    canActivate: [authGuard],
    title: 'Profile',
  },
  {
    path: 'login',
    loadComponent: () => import('./pages/auth').then((m) => m.LoginPage),
    canActivate: [guestGuard],
    title: 'Sign in',
  },
  {
    path: 'register',
    loadComponent: () => import('./pages/auth').then((m) => m.RegisterPage),
    canActivate: [guestGuard],
    title: 'Sign up',
  },
  {
    path: 'forgot-password',
    loadComponent: () => import('./pages/auth').then((m) => m.ForgotPasswordPage),
    title: 'Forgot password',
  },
  {
    path: 'reset-password',
    loadComponent: () => import('./pages/auth').then((m) => m.ResetPasswordPage),
    title: 'Reset password',
  },
  {
    path: 'verify-email',
    loadComponent: () => import('./pages/auth').then((m) => m.VerifyEmailPage),
    title: 'Verify email',
  },
  { path: '**', redirectTo: '' },
];
