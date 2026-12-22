import { DatePipe } from '@angular/common';
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Page, Project } from '../../core/api.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

@Component({
  selector: 'app-projects',
  imports: [ReactiveFormsModule, RouterLink, DatePipe],
  template: `
    <h1>Projects</h1>
    <input type="search" placeholder="Search projects" #q (input)="load(q.value)" />
    @if (canCreate) {
      <button class="new" (click)="d.showModal()">+ New project</button>
    <dialog #d aria-label="New project">
    <h2>New project</h2>
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
        <input formControlName="name" placeholder="Project name" />
        <input formControlName="description" placeholder="Description" />
        <select formControlName="priority">
          <option>low</option><option>medium</option><option>high</option><option>critical</option>
        </select>
        <label>Start date <input type="date" formControlName="start" /></label>
        <label>End date <input type="date" formControlName="end" /></label>
        @if (isAdmin) {
          <select formControlName="manager" aria-label="Project manager">
            <option value="">Choose a project manager</option>
            @for (m of managers(); track m.id) { <option [value]="m.id">{{ m.name }}</option> }
          </select>
        }
        <button [disabled]="form.invalid">Create project</button>
        <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </dialog>
    }
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <dialog #e aria-label="Edit project">
      @if (editing(); as p) {
        <h2>Edit project</h2>
        <p class="row">
          <input #name aria-label="Name" [value]="p.name" />
          <input #about aria-label="Description" [value]="p.description" />
          <select #status aria-label="Status">
            @for (s of statuses; track s) { <option [value]="s" [selected]="s === p.status">{{ s }}</option> }
          </select>
          <label>Start date <input #start type="date" [value]="p.start_date?.slice(0, 10) ?? ''" /></label>
          <label>End date <input #end type="date" [value]="p.end_date?.slice(0, 10) ?? ''" /></label>
          @if (isAdmin) {
            <select #manager aria-label="Project manager">
              <option value="">Keep current manager</option>
              @for (m of managers(); track m.id) { <option [value]="m.id" [selected]="m.id === p.manager_id">{{ m.name }}</option> }
            </select>
            <button type="button" (click)="save(p.id, { name: name.value, description: about.value, status: status.value, manager_id: manager.value ? +manager.value : undefined }, start.value, end.value); e.close()">Save changes</button>
          } @else {
            <button type="button" (click)="save(p.id, { name: name.value, description: about.value, status: status.value }, start.value, end.value); e.close()">Save changes</button>
          }
          <button type="button" class="ghost" (click)="e.close()">Cancel</button>
        </p>
      }
    </dialog>
    <div class="stats">
      @for (p of projects(); track p.id) {
        <div>
          <h2><a [routerLink]="['/tasks']" [queryParams]="{ project: p.id }">{{ p.name }}</a></h2>
          <p>{{ p.description }}</p>
          @if (p.start_date || p.end_date) {
            <p>{{ (p.start_date | date: 'mediumDate' : 'UTC') ?? 'No start' }} to {{ (p.end_date | date: 'mediumDate' : 'UTC') ?? 'no end' }}</p>
          }
          <span class="tag">{{ p.status }}</span> <span class="tag">{{ p.priority }}</span>
          @if (canCreate) {
            <p class="actions">
              <button type="button" class="ghost" (click)="editing.set(p); e.showModal()">Edit</button>
              <button type="button" class="ghost" (click)="remove(p)">Delete</button>
            </p>
          }
        </div>
      } @empty { <p>{{ loading() ? 'Loading…' : 'No projects found.' }}</p> }
    </div>
  `,
})
export class Projects {
  private http = inject(HttpClient);
  canCreate = inject(AuthStore).role() !== 'team_member';
  isAdmin = inject(AuthStore).role() === 'org_admin';
  managers = signal<{ id: number; name: string; role: string }[]>([]);
  projects = signal<Project[]>([]);
  loading = signal(true);
  error = signal('');
  form = inject(FormBuilder).nonNullable.group({ name: ['', Validators.required], description: '', priority: 'medium', start: '', end: '', manager: '' });

  constructor() {
    this.load();
    if (this.isAdmin) {
      this.http.get<Page<{ id: number; name: string; role: string }>>('/api/users', { params: { page_size: 100 } })
        .subscribe((r) => this.managers.set(r.data.filter((u) => u.role === 'project_manager')));
    }
  }
  private toTime = (day: string) => (day ? `${day}T00:00:00Z` : undefined);

  load(q = '') {
    this.http.get<Page<Project>>('/api/projects', { params: { q, page_size: 100 } }).subscribe({
      next: (r) => { this.projects.set(r.data); this.loading.set(false); },
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
  statuses = ['planning', 'active', 'on_hold', 'completed', 'archived'];
  editing = signal<Project | undefined>(undefined);
  save(id: number, fields: object, start: string, end: string) {
    const body = { ...fields, start_date: this.toTime(start), end_date: this.toTime(end), clear_start_date: !start, clear_end_date: !end };
    this.error.set('');
    this.http.patch(`/api/projects/${id}`, body).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  remove(p: Project) {
    if (!confirm(`Delete project "${p.name}"?`)) return;
    this.error.set('');
    this.http.delete(`/api/projects/${p.id}`).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  create() {
    this.error.set('');
    const { start, end, manager, ...rest } = this.form.getRawValue();
    const body = { ...rest, start_date: this.toTime(start), end_date: this.toTime(end), manager_id: manager ? +manager : undefined };
    this.http.post('/api/projects', body).subscribe({
      next: () => { this.form.reset(); this.load(); },
      error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)),
    });
  }
}
