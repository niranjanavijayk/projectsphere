// Imports
import { ChangeDetectionStrategy } from '@angular/core';
import { Component, DestroyRef, OnInit, computed, inject, input, output, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';
import { Query } from '../core/services/api.services';
import { StatusLabelPipe } from './pipes';

/** Search, filter, sort and paging controls shared by the list screens. */
// Component settings: tag, imports and HTML
@Component({
  selector: 'app-list-bar',                          // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [StatusLabelPipe],                        // Things the template uses
  template: `
    <!-- Box that groups things -->
    <div class="row">
      <!-- Input box -->
      <input type="search" aria-label="Search" placeholder="Search" (input)="search.next($any($event.target).value)" />
      <!-- Show only if true -->
      @if (filterKey()) {
        <!-- Dropdown list -->
        <select [attr.aria-label]="filterKey()" (change)="set({ filter: $any($event.target).value })">
          <!-- One choice -->
          <option value="">All</option>
          <!-- Repeat for each item -->
          @for (o of filterOptions(); track o) { <option [value]="o">{{ o | statusLabel }}</option> }
        </select>
      }
      <!-- Dropdown list -->
      <select aria-label="Sort by" (change)="set({ sort: $any($event.target).value })">
        <!-- Repeat for each item -->
        @for (s of sorts(); track s) { <option [value]="s">Sort by {{ s | statusLabel }}</option> }
      </select>
      <!-- Button; (click) runs a function -->
      <button type="button" class="ghost" (click)="set({ order: state().order === 'asc' ? 'desc' : 'asc' })">
        {{ state().order === 'asc' ? 'Ascending' : 'Descending' }}
      </button>
      <!-- Button; (click) runs a function -->
      <button type="button" class="ghost" [disabled]="state().page === 1" (click)="go(-1)">Previous</button>
      <!-- Small text -->
      <span>Page {{ state().page }} of {{ pages() }}</span>
      <!-- Button; (click) runs a function -->
      <button type="button" class="ghost" [disabled]="state().page >= pages()" (click)="go(1)">Next</button>
    </div>
  `,
})

// The list bar class
export class ListBar implements OnInit {
  // Value received from the parent component
  sorts = input.required<string[]>();
  // Value received from the parent component
  filterKey = input('');
  // Value received from the parent component
  filterOptions = input<string[]>([]);
  // Value received from the parent component
  total = input(0);
  // Event sent to the parent component
  changed = output<Query>();
  search = new Subject<string>();
  // Screen value: the view updates when it changes
  state = signal({ q: '', filter: '', sort: '', order: 'asc', page: 1 });
  // Value worked out from other signals
  pages = computed(() => Math.max(1, Math.ceil(this.total() / 12)));
  // Get a shared service (dependency injection)
  private destroyRef = inject(DestroyRef);

  // Runs when the screen opens
  ngOnInit() {
    this.state.update((s) => ({ ...s, sort: this.sorts()[0] }));
    // Wait 300 ms after typing before searching
    this.search.pipe(debounceTime(300), distinctUntilChanged(), takeUntilDestroyed(this.destroyRef))

      // Send the request and wait for the reply
      .subscribe((q) => this.set({ q }));

    // Run emit
    this.emit();
  }
  // Change a search or sort choice
  set(change: object) {
    this.state.update((s) => ({ ...s, page: 1, ...change }));

    // Run emit
    this.emit();
  }
  // Previous or next page
  go(step: number) { this.set({ page: this.state().page + step }); }
  // Send search, filter, sort and page to the parent
  private emit() {
    // Take these values out
    const { filter, ...rest } = this.state();
    this.changed.emit({ ...rest, page_size: 12, ...(filter ? { [this.filterKey()]: filter } : {}) });
  }
}
