import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

interface Stat {
  label: string;
  value: number;
}

@Component({
  selector: 'app-dashboard',
  template: `
    <h1>{{ isPlatform ? 'Platform overview' : 'Dashboard' }}</h1>
    @if (error()) {
      <p class="error" role="alert">{{ error() }}</p>
      <button (click)="load()">Try again</button>
    } @else {
      <dl class="stats">
        @for (stat of stats(); track stat.label) {
          <div><dt>{{ stat.label }}</dt><dd>{{ stat.value }}</dd></div>
        } @empty {
          <p>Loading…</p>
        }
      </dl>
    }
  `,
})
export class Dashboard implements OnInit {
  private http = inject(HttpClient);
  isPlatform = inject(AuthStore).role() === 'super_admin';
  stats = signal<Stat[]>([]);
  error = signal('');

  ngOnInit() {
    this.load();
  }

  load() {
    this.error.set('');
    const url = this.isPlatform ? '/api/admin/dashboard' : '/api/dashboard';
    this.http.get<any>(url).subscribe({
      next: (d) =>
        this.stats.set(
          this.isPlatform
            ? [
                { label: 'Organizations', value: d.total_tenants },
                { label: 'Active', value: d.active_tenants },
                { label: 'Inactive', value: d.inactive_tenants },
              ]
            : [
                { label: 'Projects', value: d.projects.total },
                { label: 'Tasks', value: d.tasks.total },
                { label: 'Overdue tasks', value: d.tasks.overdue },
                { label: 'My open tasks', value: d.my_open_tasks },
              ],
        ),
      error: (err: HttpErrorResponse) => this.error.set(errorMessage(err)),
    });
  }
}
