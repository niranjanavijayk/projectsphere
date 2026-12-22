import { ChangeDetectionStrategy } from '@angular/core';
import { Component, DestroyRef, OnInit, computed, inject, input, output, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Subject, debounceTime, distinctUntilChanged } from 'rxjs';
import { Query } from '../core/services/api.services';
import { StatusLabelPipe } from './pipes';

/** Search, filter, sort and paging controls shared by the list screens. */
@Component({
  selector: 'app-list-bar',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [StatusLabelPipe],
  template: `
    <div class="row">
      <input type="search" aria-label="Search" placeholder="Search" (input)="search.next($any($event.target).value)" />
      @if (filterKey()) {
        <select [attr.aria-label]="filterKey()" (change)="set({ filter: $any($event.target).value })">
          <option value="">All</option>
          @for (o of filterOptions(); track o) { <option [value]="o">{{ o | statusLabel }}</option> }
        </select>
      }
      <select aria-label="Sort by" (change)="set({ sort: $any($event.target).value })">
        @for (s of sorts(); track s) { <option [value]="s">Sort by {{ s | statusLabel }}</option> }
      </select>
      <button type="button" class="ghost" (click)="set({ order: state().order === 'asc' ? 'desc' : 'asc' })">
        {{ state().order === 'asc' ? 'Ascending' : 'Descending' }}
      </button>
      <button type="button" class="ghost" [disabled]="state().page === 1" (click)="go(-1)">Previous</button>
      <span>Page {{ state().page }} of {{ pages() }}</span>
      <button type="button" class="ghost" [disabled]="state().page >= pages()" (click)="go(1)">Next</button>
    </div>
  `,
})
export class ListBar implements OnInit {
  sorts = input.required<string[]>();
  filterKey = input('');
  filterOptions = input<string[]>([]);
  total = input(0);
  changed = output<Query>();
  search = new Subject<string>();
  state = signal({ q: '', filter: '', sort: '', order: 'asc', page: 1 });
  pages = computed(() => Math.max(1, Math.ceil(this.total() / 12)));
  private destroyRef = inject(DestroyRef);

  ngOnInit() {
    this.state.update((s) => ({ ...s, sort: this.sorts()[0] }));
    this.search.pipe(debounceTime(300), distinctUntilChanged(), takeUntilDestroyed(this.destroyRef))
      .subscribe((q) => this.set({ q }));
    this.emit();
  }
  set(change: object) {
    this.state.update((s) => ({ ...s, page: 1, ...change }));
    this.emit();
  }
  go(step: number) { this.set({ page: this.state().page + step }); }
  private emit() {
    const { filter, ...rest } = this.state();
    this.changed.emit({ ...rest, page_size: 12, ...(filter ? { [this.filterKey()]: filter } : {}) });
  }
}
