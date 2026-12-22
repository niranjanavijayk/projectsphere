import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { Page } from '../../core/api.models';
import { errorMessage } from '../../core/error-message';

interface Entry { id: number; actor_id?: number; action: string; entity_type: string; entity_id?: number; created_at: string; }

@Component({
  selector: 'app-audit',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  template: `
    <h1>Audit log</h1>
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <table>
      <tr><td>When</td><td>Action</td><td>Record</td><td>User ID</td></tr>
      @for (e of entries(); track e.id) {
        <tr><td>{{ e.created_at | date: 'medium' }}</td><td>{{ e.action }}</td><td>{{ e.entity_type }} {{ e.entity_id }}</td><td>{{ e.actor_id }}</td></tr>
      } @empty { <tr><td colspan="4">{{ loading() ? 'Loading…' : 'No activity yet.' }}</td></tr> }
    </table>
    <p class="row">
      <button (click)="load(page() - 1)" [disabled]="page() === 1">Previous</button>
      <button (click)="load(page() + 1)" [disabled]="page() * 20 >= total()">Next</button>
    </p>
  `,
})
export class Audit {
  private data = inject(DataService);
  entries = signal<Entry[]>([]);
  page = signal(1);
  total = signal(0);
  loading = signal(true);
  error = signal('');

  constructor() { this.load(1); }
  load(page: number) {
    this.data.auditLog<Entry>({ page, page_size: 20, sort: 'created_at', order: 'desc' }).subscribe({
      next: (r) => { this.entries.set(r.data); this.total.set(r.total); this.page.set(page); this.loading.set(false); },
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
}
