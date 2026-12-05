import { Routes } from '@angular/router';
import { adminGuard } from '@samec/shared';

export const routes: Routes = [
  { path: 'login', loadComponent: () => import('./pages/login').then((m) => m.LoginPage), title: 'Admin · Sign in' },
  {
    path: '',
    loadComponent: () => import('./layout').then((m) => m.Layout),
    canActivate: [adminGuard],
    children: [
      {
        path: '',
        loadComponent: () => import('./pages/dashboard').then((m) => m.DashboardPage),
        title: 'Admin · Dashboard',
      },
      {
        path: 'tables/:table',
        loadComponent: () => import('./pages/table').then((m) => m.TablePage),
        title: 'Admin · Table',
      },
    ],
  },
  { path: '**', redirectTo: '' },
];
