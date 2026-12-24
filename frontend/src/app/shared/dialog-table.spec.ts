// TEST: checks dialog table

import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { DataTable } from './data-table';
import { Dialog } from './dialog';

@Component({
  imports: [DataTable],
  template: `<app-data-table [rows]="rows" [headers]="['Name']" empty="No people.">
    <ng-template let-p><td>{{ p.name }}</td></ng-template>
  </app-data-table>`,
})
class Host { rows: { id: number; name: string }[] = [{ id: 1, name: 'Asha' }]; }

describe('shared table and dialog', () => {
  it('renders headings and one row per item', async () => {
    const fixture = TestBed.createComponent(Host);
    await fixture.whenStable();
    const text = fixture.nativeElement.textContent;
    expect(text).toContain('Name');
    expect(text).toContain('Asha');
  });

  it('shows the empty message without rows', async () => {
    const fixture = TestBed.createComponent(Host);
    fixture.componentInstance.rows = [];
    await fixture.whenStable();
    expect(fixture.nativeElement.textContent).toContain('No people.');
  });

  it('labels the dialog with its heading', async () => {
    const fixture = TestBed.createComponent(Dialog);
    fixture.componentRef.setInput('heading', 'Add person');
    await fixture.whenStable();
    expect(fixture.nativeElement.querySelector('dialog').getAttribute('aria-label')).toBe('Add person');
  });
});
