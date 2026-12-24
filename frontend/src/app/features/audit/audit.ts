// Imports
import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { Page } from '../../core/api.models';
import { errorMessage } from '../../core/error-message';

// Shape of a entry
interface Entry { id: number; actor_id?: number; action: string; entity_type: string; entity_id?: number; created_at: string; }

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-audit',                             // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [DatePipe],                               // Things the template uses
  template: `
    <!-- Heading -->
    <h1>Audit log</h1>
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <!-- Table -->
    <table>
      <!-- Table row -->
      <tr><td>When</td><td>Action</td><td>Record</td><td>User ID</td></tr>
      <!-- Repeat for each item -->
      @for (e of entries(); track e.id) {
        <!-- Table row -->
        <tr><td>{{ e.created_at | date: 'medium' }}</td><td>{{ e.action }}</td><td>{{ e.entity_type }} {{ e.entity_id }}</td><td>{{ e.actor_id }}</td></tr>
      } @empty { <tr><td colspan="4">{{ loading() ? 'Loading…' : 'No activity yet.' }}</td></tr> }
    </table>
    <!-- Line of text -->
    <p class="row">
      <!-- Button; (click) runs a function -->
      <button (click)="load(page() - 1)" [disabled]="page() === 1">Previous</button>
      <!-- Button; (click) runs a function -->
      <button (click)="load(page() + 1)" [disabled]="page() * 20 >= total()">Next</button>
    </p>
  `,
})

// The audit class
export class Audit {
  // Get a shared service (dependency injection)
  private data = inject(DataService);
  // Screen value: the view updates when it changes
  entries = signal<Entry[]>([]);
  // Screen value: the view updates when it changes
  page = signal(1);
  // Screen value: the view updates when it changes
  total = signal(0);
  // Screen value: the view updates when it changes
  loading = signal(true);
  // Screen value: the view updates when it changes
  error = signal('');

  // Runs when the component is created
  constructor() { this.load(1); }
  // Fetch data and show it
  load(page: number) {
    // Call the API; subscribe starts the request
    this.data.auditLog<Entry>({ page, page_size: 20, sort: 'created_at', order: 'desc' }).subscribe({
      // When it succeeds
      next: (r) => { this.entries.set(r.data); this.total.set(r.total); this.page.set(page); this.loading.set(false); },

      // When it fails
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
}
