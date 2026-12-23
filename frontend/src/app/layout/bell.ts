import { DataService } from '../core/services/data.service';
import { ChangeDetectionStrategy, Component, ElementRef, HostListener, OnDestroy, inject, signal } from '@angular/core';
import { Note } from '../core/api.models';

@Component({
  selector: 'app-bell',
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <button type="button" class="account-action notifications" (click)="toggle()" [attr.aria-expanded]="open()">
      <span>Notifications</span>
      @if (unread()) { <b class="unread-count">{{ unread() }}</b> }
    </button>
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
  private data = inject(DataService);
  private elementRef = inject(ElementRef<HTMLElement>);
  unread = signal(0);
  notes = signal<Note[]>([]);
  open = signal(false);
  private timer = setInterval(() => this.count(), 30000);

  constructor() { this.count(); }
  ngOnDestroy() { clearInterval(this.timer); }

  @HostListener('document:pointerdown', ['$event'])
  closeOutside(event: PointerEvent) {
    if (this.open() && !this.elementRef.nativeElement.contains(event.target as Node)) {
      this.open.set(false);
    }
  }

  @HostListener('document:keydown.escape')
  closeOnEscape() {
    this.open.set(false);
  }

  count() {
    this.data.unreadCount().subscribe((r) => this.unread.set(r.unread));
  }
  toggle() {
    this.open.update((v) => !v);
    if (this.open()) this.data.notifications().subscribe((r) => this.notes.set(r.data));
  }
  readAll() {
    this.data.readAll().subscribe(() => {
      this.unread.set(0);
      this.notes.update((list) => list.map((n) => ({ ...n, is_read: true })));
    });
  }
}
