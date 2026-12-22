import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

interface Stat {
  label: string;
  value: number;
}

@Component({
  selector: 'app-dashboard',
  changeDetection: ChangeDetectionStrategy.OnPush,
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
    @for (bar of bars(); track bar.label) {
      <label class="bar">{{ bar.label }}: {{ bar.value }} <meter min="0" [max]="bar.max" [value]="bar.value"></meter></label>
    }
  `,
})
export class Dashboard implements OnInit {
  private data = inject(DataService);
  isPlatform = inject(AuthStore).role() === 'super_admin';
  stats = signal<Stat[]>([]);
  bars = signal<{ label: string; value: number; max: number }[]>([]);
  error = signal('');

  ngOnInit() {
    this.load();
  }

  load() {
    this.error.set('');
    const url = this.isPlatform ? '/api/admin/dashboard' : '/api/dashboard';
    this.data.dashboard<any>(url).subscribe({
      next: (d) => {
        const chart = (kind: string, s?: { total: number; by_status: Record<string, number> }) =>
          Object.entries(s?.by_status ?? {}).map(([k, value]) => ({ label: `${kind} ${k.replace('_', ' ')}`, value, max: s!.total || 1 }));
        this.bars.set([...chart('Tasks', d.tasks), ...chart('Projects', d.projects)]);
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
        );
      },
      error: (err: HttpErrorResponse) => this.error.set(errorMessage(err)),
    });
  }
}
