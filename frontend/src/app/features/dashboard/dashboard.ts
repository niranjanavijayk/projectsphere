// Imports
import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, OnInit, inject, signal } from '@angular/core';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

// Shape of a stat
interface Stat {
  label: string;
  value: number;
}

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-dashboard',                         // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  template: `
    <!-- Heading -->
    <h1>{{ isPlatform ? 'Platform overview' : 'Dashboard' }}</h1>
    <!-- Show the error message, if any -->
    @if (error()) {
      <!-- Error message -->
      <p class="error" role="alert">{{ error() }}</p>
      <!-- Button; (click) runs a function -->
      <button (click)="load()">Try again</button>
    <!-- Otherwise -->
    } @else {
      <!-- List of number cards -->
      <dl class="stats">
        <!-- Repeat for each item -->
        @for (stat of stats(); track stat.label) {
          <!-- Box that groups things -->
          <div><dt>{{ stat.label }}</dt><dd>{{ stat.value }}</dd></div>
        <!-- Shown when the list is empty -->
        } @empty {
          <!-- Line of text -->
          <p>Loading…</p>
        }
      </dl>
    }
    <!-- Repeat for each item -->
    @for (bar of bars(); track bar.label) {
      <!-- Label -->
      <label class="bar">{{ bar.label }}: {{ bar.value }} <meter min="0" [max]="bar.max" [value]="bar.value"></meter></label>
    }
  `,
})

// The dashboard class
export class Dashboard implements OnInit {
  // Get a shared service (dependency injection)
  private data = inject(DataService);

  // IsPlatform: read from a shared service
  isPlatform = inject(AuthStore).role() === 'super_admin';
  // Screen value: the view updates when it changes
  stats = signal<Stat[]>([]);
  // Screen value: the view updates when it changes
  bars = signal<{ label: string; value: number; max: number }[]>([]);
  // Screen value: the view updates when it changes
  error = signal('');

  // Runs when the screen opens
  ngOnInit() {
    // Run load
    this.load();
  }

  // Super Admin and organization users use different APIs
  load() {
    // Clear the old error
    this.error.set('');

    // Keep url
    const url = this.isPlatform ? '/api/admin/dashboard' : '/api/dashboard';
    // Call the API; subscribe starts the request
    this.data.dashboard<any>(url).subscribe({
      // When it succeeds
      next: (d) => {
        // Keep chart
        const chart = (kind: string, s?: { total: number; by_status: Record<string, number> }) =>
          Object.entries(s?.by_status ?? {}).map(([k, value]) => ({ label: `${kind} ${k.replace('_', ' ')}`, value, max: s!.total || 1 }));

        // Update bars on screen
        this.bars.set([...chart('Tasks', d.tasks), ...chart('Projects', d.projects)]);

        // Update stats on screen
        this.stats.set(
          this.isPlatform
            ? [
                { label: 'Organizations', value: d.total_tenants },   // Card: Organizations
                { label: 'Active', value: d.active_tenants },         // Card: Active
                { label: 'Inactive', value: d.inactive_tenants },     // Card: Inactive
              ]
            : [
                { label: 'Projects', value: d.projects.total },       // Card: Projects
                { label: 'Tasks', value: d.tasks.total },             // Card: Tasks
                { label: 'Overdue tasks', value: d.tasks.overdue },   // Card: Overdue tasks
                { label: 'My open tasks', value: d.my_open_tasks },   // Card: My open tasks
              ],
        );
      },
      error: (err: HttpErrorResponse) => this.error.set(errorMessage(err)),   // When it fails
    });
  }
}
