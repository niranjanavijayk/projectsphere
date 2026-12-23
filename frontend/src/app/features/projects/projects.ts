import { Dialog } from '../../shared/dialog';
import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { DatePipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Page, Project } from '../../core/api.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';
import { Query, ProjectService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';
import { HasRoleDirective } from '../../shared/directives';
import { StatusLabelPipe } from '../../shared/pipes';
import { datesInOrder, problem, title } from '../../shared/validation';

@Component({
  selector: 'app-projects',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Dialog, ReactiveFormsModule, RouterLink, DatePipe, ListBar, HasRoleDirective, StatusLabelPipe],
  template: `
    <h1>Projects</h1>
    <app-list-bar [sorts]="['name', 'status', 'start_date', 'end_date', 'created_at']" filterKey="status"
      [filterOptions]="statuses" [total]="total()" (changed)="query = $event; load()" />
    <ng-container *appHasRole="['org_admin', 'project_manager']">
      <button class="new" (click)="d.showModal()">+ New project</button>
    <app-dialog #d heading="New project">
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
        <small>* required</small>
        <input formControlName="name" placeholder="Project name *" maxlength="200" />
        @if (problem(form.controls.name, 'Project name'); as message) { <small class="error">{{ message }}</small> }
        <input formControlName="description" placeholder="Description" />
        <select formControlName="priority">
          <option>low</option><option>medium</option><option>high</option><option>critical</option>
        </select>
        <label>Start date <input type="date" formControlName="start" /></label>
        <label>End date <input type="date" formControlName="end" /></label>
        @if (form.hasError('dateOrder')) { <small class="error">End date cannot be before the start date.</small> }
        @if (isAdmin) {
          <select formControlName="manager" aria-label="Project manager">
            <option value="">Choose a project manager *</option>
            @for (m of managers(); track m.id) { <option [value]="m.id">{{ m.name }}</option> }
          </select>
          @if (problem(form.controls.manager, 'Project manager'); as message) { <small class="error">{{ message }}</small> }
          @if (!managers().length) { <small class="error">Add a Project Manager under People first.</small> }
        }
        <button [disabled]="form.invalid || saving()">Create project</button>
        <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
    </ng-container>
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
          <span class="tag">{{ p.status | statusLabel }}</span> <span class="tag">{{ p.priority | statusLabel }}</span>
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
  private data = inject(DataService);
  canCreate = inject(AuthStore).role() !== 'team_member';
  private api = inject(ProjectService);
  query: Query = {};
  total = signal(0);
  isAdmin = inject(AuthStore).role() === 'org_admin';
  managers = signal<{ id: number; name: string; role: string }[]>([]);
  projects = signal<Project[]>([]);
  loading = signal(true);
  error = signal('');
  saving = signal(false);
  problem = problem;
  form = inject(FormBuilder).nonNullable.group({
    name: ['', [Validators.required, title]], description: '', priority: 'medium', start: '', end: '',
    manager: ['', this.isAdmin ? Validators.required : []],
  }, { validators: datesInOrder('start', 'end') });

  constructor() {
    if (this.isAdmin) {
      this.data.people<{ id: number; name: string; role: string }>()
        .subscribe((r) => this.managers.set(r.data.filter((u) => u.role === 'project_manager')));
    }
  }
  private toTime = (day: string) => (day ? `${day}T00:00:00Z` : undefined);

  load() {
    this.api.list(this.query).subscribe({
      next: (r) => { this.projects.set(r.data); this.total.set(r.total); this.loading.set(false); },
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
  statuses = ['planning', 'active', 'on_hold', 'completed', 'archived'];
  editing = signal<Project | undefined>(undefined);
  save(id: number, fields: object, start: string, end: string) {
    const body = { ...fields, start_date: this.toTime(start), end_date: this.toTime(end), clear_start_date: !start, clear_end_date: !end };
    this.error.set('');
    if (!(fields as { name: string }).name.trim()) return this.error.set('Project name is required.');
    if (start && end && end < start) return this.error.set('End date cannot be before the start date.');
    this.api.update(id, body).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  remove(p: Project) {
    if (!confirm(`Delete project "${p.name}"?`)) return;
    this.error.set('');
    this.api.delete(p.id).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  create() {
    if (this.saving()) return; // ignore a second submit while the first is still running
    this.saving.set(true);
    this.error.set('');
    const { start, end, manager, ...rest } = this.form.getRawValue();
    const body = { ...rest, name: rest.name.trim(), start_date: this.toTime(start), end_date: this.toTime(end), manager_id: manager ? +manager : undefined };
    this.api.create(body).subscribe({
      next: () => { this.saving.set(false); this.form.reset(); this.load(); },
      error: (e: HttpErrorResponse) => { this.saving.set(false); this.error.set(errorMessage(e)); },
    });
  }
}
