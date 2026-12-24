// TEST: checks shared

import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Organization } from '../features/organization/organization';
import { TaskDetail } from '../features/tasks/task-detail';
import { ListBar } from './list-bar';

describe('components', () => {
  beforeEach(() => TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] }));

  it('list bar resets to page 1 when the filter changes', () => {
    const fixture = TestBed.createComponent(ListBar);
    fixture.componentRef.setInput('sorts', ['name']);
    fixture.componentRef.setInput('filterKey', 'role');
    const bar = fixture.componentInstance;
    const sent: Record<string, unknown>[] = [];
    bar.changed.subscribe((q) => sent.push(q));
    fixture.detectChanges();
    bar.go(1);
    bar.set({ filter: 'team_member' });
    expect(sent.at(-1)).toMatchObject({ page: 1, role: 'team_member', sort: 'name' });
  });

  it('company form rejects an invalid email', () => {
    const form = TestBed.createComponent(Organization).componentInstance.form;
    form.setValue({ name: 'Acme', contact_name: '', contact_email: 'wrong' });
    expect(form.invalid).toBe(true);
    form.patchValue({ contact_email: 'a@acme.test' });
    expect(form.valid).toBe(true);
  });

  it('does not post a blank comment', () => {
    const fixture = TestBed.createComponent(TaskDetail);
    fixture.componentRef.setInput('taskId', 7);
    const field = document.createElement('input');
    field.value = '   ';
    fixture.componentInstance.send(field);
    TestBed.inject(HttpTestingController).expectNone('/api/tasks/7/comments');
  });
});
