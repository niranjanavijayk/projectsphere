import { Routes } from '@angular/router';
import { authGuard, roleGuard } from './core/guards';

const dashboard = () => import('./features/dashboard/dashboard').then((m) => m.Dashboard);

export const routes: Routes = [
  { path: 'login', loadComponent: () => import('./features/auth/login').then((m) => m.Login) },
  {
    path: '',
    canActivate: [authGuard],
    loadComponent: () => import('./layout/shell').then((m) => m.Shell),
    children: [
      { path: 'platform', canActivate: [roleGuard('super_admin')], loadComponent: dashboard },
      {
        path: 'dashboard',
        canActivate: [roleGuard('org_admin', 'project_manager', 'team_member')],
        loadComponent: dashboard,
      },
      { path: '', pathMatch: 'full', redirectTo: 'dashboard' },
    ],
  },
  { path: '**', redirectTo: '' },
];
