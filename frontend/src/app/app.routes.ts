// Imports
import { Routes } from '@angular/router';
import { authGuard, roleGuard } from './core/guards';

// Lazy loading: a page downloads only when opened
const dashboard = () => import('./features/dashboard/dashboard').then((m) => m.Dashboard);

export const routes: Routes = [
  { path: 'login', loadComponent: () => import('./features/auth/login').then((m) => m.Login) },
  {
    path: '',
    pathMatch: 'full',
    loadComponent: () => import('./features/landing-chrome/landing.component').then((m) => m.LandingComponent),
  },
  {
    path: '',
    canActivate: [authGuard],
    loadComponent: () => import('./layout/shell').then((m) => m.Shell),
    children: [
      { path: 'organizations', canActivate: [roleGuard('super_admin')], loadComponent: () => import('./features/tenants/tenants').then((m) => m.Tenants) },
      { path: 'users', canActivate: [roleGuard('org_admin')], loadComponent: () => import('./features/users/users').then((m) => m.Users) },
      { path: 'projects', canActivate: [roleGuard('org_admin', 'project_manager', 'team_member')], loadComponent: () => import('./features/projects/projects').then((m) => m.Projects) },
      { path: 'tasks', canActivate: [roleGuard('org_admin', 'project_manager', 'team_member')], loadComponent: () => import('./features/tasks/board').then((m) => m.Board) },
      { path: 'organization', canActivate: [roleGuard('org_admin')], loadComponent: () => import('./features/organization/organization').then((m) => m.Organization) },
      { path: 'audit', canActivate: [roleGuard('org_admin')], loadComponent: () => import('./features/audit/audit').then((m) => m.Audit) },
      { path: 'settings', canActivate: [roleGuard('super_admin')], loadComponent: () => import('./features/settings/settings').then((m) => m.Settings) },
      { path: 'platform', canActivate: [roleGuard('super_admin')], loadComponent: dashboard },
      {
        path: 'dashboard',
        canActivate: [roleGuard('org_admin', 'project_manager', 'team_member')],
        loadComponent: dashboard,
      },
    ],
  },
  { path: '**', redirectTo: '' },
];
