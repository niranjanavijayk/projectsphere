import { Component, computed, inject } from '@angular/core';
import { Router, RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { ROLE_LABELS, Role } from '../core/auth.models';
import { AuthStore } from '../core/auth.store';
import { HttpClient } from '@angular/common/http';

// Add one line here for each new page.
const NAV: { label: string; path: string; roles: Role[] }[] = [
  { label: 'Platform overview', path: '/platform', roles: ['super_admin'] },
  { label: 'Dashboard', path: '/dashboard', roles: ['org_admin', 'project_manager', 'team_member'] },
];

@Component({
  selector: 'app-shell',
  imports: [RouterOutlet, RouterLink, RouterLinkActive],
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
      <button (click)="logout()">Sign out</button>
    </header>
    <main><router-outlet /></main>
  `,
})
export class Shell {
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
