import { ChangeDetectionStrategy } from '@angular/core';
import { Component, computed, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ROLE_LABELS, Role } from '../core/auth.models';
import { AuthStore } from '../core/auth.store';
import { Bell } from './bell';
import { HttpClient } from '@angular/common/http';

// Add one line here for each new page.
const NAV: { label: string; path: string; roles: Role[] }[] = [
  { label: 'Platform overview', path: '/platform', roles: ['super_admin'] },
  { label: 'Dashboard', path: '/dashboard', roles: ['org_admin', 'project_manager', 'team_member'] },
  { label: 'Projects', path: '/projects', roles: ['org_admin', 'project_manager', 'team_member'] },
  { label: 'Task board', path: '/tasks', roles: ['org_admin', 'project_manager', 'team_member'] },
  { label: 'People', path: '/users', roles: ['org_admin'] },
  { label: 'Company profile', path: '/organization', roles: ['org_admin'] },
  { label: 'Audit log', path: '/audit', roles: ['org_admin'] },
  { label: 'Organizations', path: '/organizations', roles: ['super_admin'] },
];

@Component({
  selector: 'app-shell',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Bell, RouterOutlet, RouterLink, RouterLinkActive],
  template: `
    <header>
      <strong>ProjectSphere</strong>
      <nav>
        @for (item of links(); track item.path) {
          <a [routerLink]="item.path" routerLinkActive="active">{{ item.label }}</a>
        }
      </nav>
      @if (auth.user(); as user) {
        <span>{{ user.name }}, {{ labels[user.role] }}</span>
      }
      @if (auth.role() !== 'super_admin') { <app-bell /> }
      <button type="button" (click)="toggleTheme()">{{ light ? 'Dark mode' : 'Light mode' }}</button>
      <button (click)="logout()">Sign out</button>
    </header>
    <main><router-outlet /></main>
  `,
})
export class Shell {
  light = false;
  constructor() {
    try { this.light = localStorage.getItem('theme') === 'light'; } catch { /* storage blocked */ }
    document.body.classList.toggle('light', this.light);
  }
  toggleTheme() {
    this.light = !this.light;
    document.body.classList.toggle('light', this.light);
    try { localStorage.setItem('theme', this.light ? 'light' : 'dark'); } catch { /* storage blocked */ }
  }
  auth = inject(AuthStore);
  private http = inject(HttpClient);
  private router = inject(Router);
  labels = ROLE_LABELS;
  links = computed(() => NAV.filter((item) => item.roles.includes(this.auth.role()!)));

  logout() {
    const done = () => {
      this.auth.clear();
      this.router.navigateByUrl('/login');
    };
    this.http.post('/api/auth/logout', {}).subscribe({ next: done, error: done });
  }
}
