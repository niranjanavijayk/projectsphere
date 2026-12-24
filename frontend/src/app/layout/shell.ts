// Imports
import { DataService } from '../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { Component, computed, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ROLE_LABELS, Role } from '../core/auth.models';
import { AuthStore } from '../core/auth.store';
import { Bell } from './bell';

// Add one line here for each new page.
const NAV: { label: string; path: string; roles: Role[] }[] = [
  { label: 'Platform overview', path: '/platform', roles: ['super_admin'] },   // Card: Platform overview

  // Card: Dashboard
  { label: 'Dashboard', path: '/dashboard', roles: ['org_admin', 'project_manager', 'team_member'] },

  // Card: Projects
  { label: 'Projects', path: '/projects', roles: ['org_admin', 'project_manager', 'team_member'] },

  // Card: Task board
  { label: 'Task board', path: '/tasks', roles: ['org_admin', 'project_manager', 'team_member'] },
  { label: 'People', path: '/users', roles: ['org_admin'] },                    // Card: People
  { label: 'Company profile', path: '/organization', roles: ['org_admin'] },    // Card: Company profile
  { label: 'Audit log', path: '/audit', roles: ['org_admin'] },                 // Card: Audit log
  { label: 'Organizations', path: '/organizations', roles: ['super_admin'] },   // Card: Organizations
  { label: 'Platform settings', path: '/settings', roles: ['super_admin'] },    // Card: Platform settings
];

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-shell',                                         // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,               // Redraw only when needed
  imports: [Bell, RouterOutlet, RouterLink, RouterLinkActive],   // Things the template uses
  template: `
    <header>
      <!-- Bold text -->
      <strong>ProjectSphere</strong>
      <nav>
        <!-- Repeat for each item -->
        @for (item of links(); track item.path) {
          <a [routerLink]="item.path" routerLinkActive="active">{{ item.label }}</a>
        }
      </nav>
      <!-- Box that groups things -->
      <div class="account">
        <!-- Show only if true -->
        @if (auth.user(); as user) {
          <!-- Box that groups things -->
          <div class="profile">
            <!-- Small text -->
            <span class="avatar" aria-hidden="true">{{ initials(user.name) }}</span>
            <!-- Small text -->
            <span class="profile-copy">
              <!-- Bold text -->
              <strong>{{ user.name }}</strong>
              <!-- Small note -->
              <small>{{ labels[user.role] }}</small>
            </span>
          </div>
        }
        @if (auth.role() !== 'super_admin') { <app-bell /> }
        <!-- Button; (click) runs a function -->
        <button type="button" class="account-action" (click)="toggleTheme()" [attr.aria-label]="light ? 'Switch to dark mode' : 'Switch to light mode'">
          {{ light ? 'Dark mode' : 'Light mode' }}
        </button>
        <!-- Button; (click) runs a function -->
        <button type="button" class="account-action" (click)="logout()">Sign out</button>
      </div>
    </header>
    <main><router-outlet /></main>
  `,
})

// The shell class
export class Shell {
  light = false;
  // Runs when the component is created
  constructor() {
    try { this.light = localStorage.getItem('theme') === 'light'; } catch { /* storage blocked */ }
    document.body.classList.toggle('light', this.light);
  }

  // Toggle theme
  toggleTheme() {
    this.light = !this.light;
    document.body.classList.toggle('light', this.light);
    try { localStorage.setItem('theme', this.light ? 'light' : 'dark'); } catch { /* storage blocked */ }
  }

  // Get the auth service
  auth = inject(AuthStore);
  // Get a shared service (dependency injection)
  private data = inject(DataService);
  // Get a shared service (dependency injection)
  private router = inject(Router);
  labels = ROLE_LABELS;
  // Value worked out from other signals
  links = computed(() => NAV.filter((item) => item.roles.includes(this.auth.role()!)));

  // Initials
  initials(name: string): string {
    return name   // Return the result
      .trim()
      .split(/\s+/)
      .slice(0, 2)
      .map((part) => part[0]?.toUpperCase())
      .join('');
  }

  // Sign out
  logout() {
    // Keep done
    const done = () => {
      // Call the service: clear
      this.auth.clear();
      this.router.navigateByUrl('/login');
    };
    // Call the API; subscribe starts the request
    this.data.logout().subscribe({ next: done, error: done });
  }
}
