import { ChangeDetectionStrategy } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Component, OnDestroy, inject, signal } from '@angular/core';
import { Note, Page } from '../core/api.models';

@Component({
  selector: 'app-bell',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <button (click)="toggle()">🔔 Notifications @if (unread()) { <b>({{ unread() }})</b> }</button>
    @if (open()) {
      <div class="notes">
        <button (click)="readAll()">Mark all read</button>
        @for (n of notes(); track n.id) { <p [class.unread]="!n.is_read">{{ n.message }}</p> }
        @empty { <p>No notifications yet.</p> }
      </div>
    }
  `,
})
export class Bell implements OnDestroy {
  private http = inject(HttpClient);
  unread = signal(0);
  notes = signal<Note[]>([]);
  open = signal(false);
  private timer = setInterval(() => this.count(), 30000);

  constructor() { this.count(); }
  ngOnDestroy() { clearInterval(this.timer); }

  count() {
    this.http.get<{ unread: number }>('/api/notifications/unread-count').subscribe((r) => this.unread.set(r.unread));
  }
  toggle() {
    this.open.update((v) => !v);
    if (this.open()) this.http.get<Page<Note>>('/api/notifications').subscribe((r) => this.notes.set(r.data));
  }
  readAll() {
    this.http.post('/api/notifications/read-all', {}).subscribe(() => {
      this.unread.set(0);
      this.notes.update((list) => list.map((n) => ({ ...n, is_read: true })));
    });
  }
}
