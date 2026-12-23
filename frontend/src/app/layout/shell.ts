import { DataService } from '../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { Component, computed, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ROLE_LABELS, Role } from '../core/auth.models';
import { AuthStore } from '../core/auth.store';
import { Bell } from './bell';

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
  { label: 'Platform settings', path: '/settings', roles: ['super_admin'] },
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
      <div class="account">
        @if (auth.user(); as user) {
          <div class="profile">
            <span class="avatar" aria-hidden="true">{{ initials(user.name) }}</span>
            <span class="profile-copy">
              <strong>{{ user.name }}</strong>
              <small>{{ labels[user.role] }}</small>
            </span>
          </div>
        }
        @if (auth.role() !== 'super_admin') { <app-bell /> }
        <button type="button" class="account-action" (click)="toggleTheme()" [attr.aria-label]="light ? 'Switch to dark mode' : 'Switch to light mode'">
          {{ light ? 'Dark mode' : 'Light mode' }}
        </button>
        <button type="button" class="account-action" (click)="logout()">Sign out</button>
      </div>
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
  private data = inject(DataService);
  private router = inject(Router);
  labels = ROLE_LABELS;
  links = computed(() => NAV.filter((item) => item.roles.includes(this.auth.role()!)));

  initials(name: string): string {
    return name
      .trim()
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('');
  }

  logout() {
    const done = () => {
      this.auth.clear();
      this.router.navigateByUrl('/login');
    };
    this.data.logout().subscribe({ next: done, error: done });
  }
}
