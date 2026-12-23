import { NgTemplateOutlet } from '@angular/common';
import { ChangeDetectionStrategy, Component, TemplateRef, contentChild, input } from '@angular/core';
import { EmptyState } from './ui';

/** Table with optional headings and an empty state. The page supplies the cells of one row. */
@Component({
  selector: 'app-data-table',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [NgTemplateOutlet, EmptyState],
  template: `
    <table>
      @if (headers().length) { <tr>@for (h of headers(); track h) { <th>{{ h }}</th> }</tr> }
      @for (item of rows(); track item.id) {
        <tr><ng-container *ngTemplateOutlet="row(); context: { $implicit: item }" /></tr>
      } @empty { <tr><td [attr.colspan]="headers().length || null"><app-empty-state [message]="empty()" /></td></tr> }
    </table>
  `,
})
export class DataTable {
  rows = input.required<readonly { id: number }[]>();
  headers = input<string[]>([]);
  empty = input('Nothing to show.');
  row = contentChild.required<TemplateRef<unknown>>(TemplateRef);
}
