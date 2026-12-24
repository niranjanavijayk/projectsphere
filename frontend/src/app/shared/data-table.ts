// Imports
import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, TemplateRef, contentChild, input } from '@angular/core';
import { EmptyState } from './ui';

/** Table with optional headings and an empty state. The page supplies the cells of one row. */
// Component settings: tag, imports and HTML
@Component({
  selector: 'app-data-table',                        // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [NgTemplateOutlet, EmptyState],           // Things the template uses
  template: `
    <!-- Table -->
    <table>
      @if (headers().length) { <tr>@for (h of headers(); track h) { <th>{{ h }}</th> }</tr> }
      <!-- Repeat for each item -->
      @for (item of rows(); track item.id) {
        <!-- Table row -->
        <tr><ng-container *ngTemplateOutlet="row(); context: { $implicit: item }" /></tr>
      } @empty { <tr><td [attr.colspan]="headers().length || null"><app-empty-state [message]="empty()" /></td></tr> }
    </table>
  `,
})

// The data table class
export class DataTable {
  // Value received from the parent component
  rows = input.required<readonly { id: number }[]>();
  // Value received from the parent component
  headers = input<string[]>([]);
  // Value received from the parent component
  empty = input('Nothing to show.');
  row = contentChild.required<TemplateRef<unknown>>(TemplateRef);
}
