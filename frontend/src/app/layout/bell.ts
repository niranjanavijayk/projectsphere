// Imports
import { DataService } from '../core/services/data.service';
import { ChangeDetectionStrategy, Component, ElementRef, HostListener, OnDestroy, inject, signal } from '@angular/core';
import { Note } from '../core/api.models';

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-bell',                              // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  template: `
    <!-- Button; (click) runs a function -->
    <button type="button" class="account-action notifications" (click)="toggle()" [attr.aria-expanded]="open()">
      <!-- Small text -->
      <span>Notifications</span>
      @if (unread()) { <b class="unread-count">{{ unread() }}</b> }
    </button>
    <!-- Show only if true -->
    @if (open()) {
      <!-- Box that groups things -->
      <div class="notes">
        <!-- Button; (click) runs a function -->
        <button (click)="readAll()">Mark all read</button>
        <!-- Repeat for each item -->
        @for (n of notes(); track n.id) { <p [class.unread]="!n.is_read">{{ n.message }}</p> }
        @empty { <p>No notifications yet.</p> }
      </div>
    }
  `,
})

// The bell class
export class Bell implements OnDestroy {
  // Get a shared service (dependency injection)
  private data = inject(DataService);
  // Get a shared service (dependency injection)
  private elementRef = inject(ElementRef<HTMLElement>);
  // Screen value: the view updates when it changes
  unread = signal(0);
  // Screen value: the view updates when it changes
  notes = signal<Note[]>([]);
  // Screen value: the view updates when it changes
  open = signal(false);
  private timer = setInterval(() => this.count(), 30000);

  // Runs when the component is created
  constructor() { this.count(); }
  // Cleanup when leaving the screen
  ngOnDestroy() { clearInterval(this.timer); }

  @HostListener('document:pointerdown', ['$event'])

  // Close outside
  closeOutside(event: PointerEvent) {
    // Check the condition
    if (this.open() && !this.elementRef.nativeElement.contains(event.target as Node)) {
      // Update open on screen
      this.open.set(false);
    }
  }

  @HostListener('document:keydown.escape')

  // Close on escape
  closeOnEscape() {
    // Update open on screen
    this.open.set(false);
  }

  // Get the unread count
  count() {
    // Call the API; subscribe starts the request
    this.data.unreadCount().subscribe((r) => this.unread.set(r.unread));
  }
  // Switch on or off
  toggle() {
    this.open.update((v) => !v);

    // Check the condition
    if (this.open()) this.data.notifications().subscribe((r) => this.notes.set(r.data));
  }
  // Mark notifications as read
  readAll() {
    // Call the API; subscribe starts the request
    this.data.readAll().subscribe(() => {
      // Update unread on screen
      this.unread.set(0);
      this.notes.update((list) => list.map((n) => ({ ...n, is_read: true })));
    });
  }
}
