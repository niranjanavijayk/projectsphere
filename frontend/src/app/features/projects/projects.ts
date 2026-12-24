// Imports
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

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-projects',                          // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed

  // Things the template uses
  imports: [Dialog, ReactiveFormsModule, RouterLink, DatePipe, ListBar, HasRoleDirective, StatusLabelPipe],
  template: `
    <!-- Heading -->
    <h1>Projects</h1>
    <!-- Search, filter, sort and paging bar -->
    <app-list-bar [sorts]="['name', 'status', 'start_date', 'end_date', 'created_at']" filterKey="status"
      [filterOptions]="statuses" [total]="total()" (changed)="query = $event; load()" />
    <ng-container *appHasRole="['org_admin', 'project_manager']">
      <!-- Opens the add popup -->
      <button class="new" (click)="d.showModal()">+ New project</button>
    <!-- Popup window -->
    <app-dialog #d heading="New project">
    <!-- Form: (ngSubmit) runs when submitted -->
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
        <!-- Small note -->
        
        <!-- Input box -->
        <input formControlName="name" placeholder="Project name *" maxlength="200" />
        @if (problem(form.controls.name, 'Project name'); as message) { <small class="error">{{ message }}</small> }
        <!-- Input box -->
        <input formControlName="description" placeholder="Description" />
        <!-- Dropdown list -->
        <select formControlName="priority">
          <!-- One choice -->
          <option>low</option><option>medium</option><option>high</option><option>critical</option>
        </select>
        <!-- Label -->
        <label>Start date <input type="date" formControlName="start" /></label>
        <!-- Label -->
        <label>End date <input type="date" formControlName="end" /></label>
        @if (form.hasError('dateOrder')) { <small class="error">End date cannot be before the start date.</small> }
        <!-- Show only if true -->
        @if (isAdmin) {
          <!-- Dropdown list -->
          <select formControlName="manager" aria-label="Project manager">
            <!-- One choice -->
            <option value="">Choose a project manager *</option>
            <!-- Repeat for each item -->
            @for (m of managers(); track m.id) { <option [value]="m.id">{{ m.name }}</option> }
          </select>
          @if (problem(form.controls.manager, 'Project manager'); as message) { <small class="error">{{ message }}</small> }
          @if (!managers().length) { <small class="error">Add a Project Manager under People first.</small> }
        }
        <!-- Button; (click) runs a function -->
        <button [disabled]="form.invalid || saving()">Create project</button>
        <!-- Button; (click) runs a function -->
        <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
    </ng-container>
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <!-- Popup window -->
    <dialog #e aria-label="Edit project">
      <!-- Show only if true -->
      @if (editing(); as p) {
        <!-- Heading -->
        <h2>Edit project</h2>
        <!-- Line of text -->
        <p class="row">
          <!-- Input box -->
          <input #name aria-label="Name" [value]="p.name" />
          <!-- Input box -->
          <input #about placeholder="Description" aria-label="Description" [value]="p.description" />
          <!-- Dropdown list -->
          <select #status aria-label="Status">
            <!-- Repeat for each item -->
            @for (s of statuses; track s) { <option [value]="s" [selected]="s === p.status">{{ s }}</option> }
          </select>
          <!-- Label -->
          <label>Start date <input #start type="date" [value]="p.start_date?.slice(0, 10) ?? ''" /></label>
          <!-- Label -->
          <label>End date <input #end type="date" [value]="p.end_date?.slice(0, 10) ?? ''" /></label>
          <!-- Show only if true -->
          @if (isAdmin) {
            <!-- Dropdown list -->
            <select #manager aria-label="Project manager">
              <!-- One choice -->
              <option value="">Keep current manager</option>
              <!-- Repeat for each item -->
              @for (m of managers(); track m.id) { <option [value]="m.id" [selected]="m.id === p.manager_id">{{ m.name }}</option> }
            </select>
            <!-- Button; (click) runs a function -->
            <button type="button" (click)="save(p.id, { name: name.value, description: about.value, status: status.value, manager_id: manager.value ? +manager.value : undefined }, start.value, end.value); e.close()">Save changes</button>
          <!-- Otherwise -->
          } @else {
            <!-- Button; (click) runs a function -->
            <button type="button" (click)="save(p.id, { name: name.value, description: about.value, status: status.value }, start.value, end.value); e.close()">Save changes</button>
          }
          <!-- Button; (click) runs a function -->
          <button type="button" class="ghost" (click)="e.close()">Cancel</button>
        </p>
      }
    </dialog>
    <!-- Box that groups things -->
    <div class="stats">
      <!-- Repeat for each item -->
      @for (p of projects(); track p.id) {
        <!-- Box that groups things -->
        <div>
          <!-- Heading -->
          <h2><a [routerLink]="['/tasks']" [queryParams]="{ project: p.id }">{{ p.name }}</a></h2>
          <!-- Line of text -->
          <p>{{ p.description }}</p>
          <!-- Show only if true -->
          @if (p.start_date || p.end_date) {
            <!-- Line of text -->
            <p>{{ (p.start_date | date: 'mediumDate' : 'UTC') ?? 'No start' }} to {{ (p.end_date | date: 'mediumDate' : 'UTC') ?? 'no end' }}</p>
          }
          <!-- Small text -->
          <span class="tag">{{ p.status | statusLabel }}</span> <span class="tag">{{ p.priority | statusLabel }}</span>
          <!-- Show only if true -->
          @if (canCreate) {
            <!-- Line of text -->
            <p class="actions">
              <!-- Button; (click) runs a function -->
              <button type="button" class="ghost" (click)="editing.set(p); e.showModal()">Edit</button>
              <!-- Button; (click) runs a function -->
              <button type="button" class="ghost" (click)="remove(p)">Delete</button>
            </p>
          }
        </div>
      } @empty { <p>{{ loading() ? 'Loading…' : 'No projects found.' }}</p> }
    </div>
  `,
})

// The projects class
export class Projects {
  // Get a shared service (dependency injection)
  private data = inject(DataService);

  // CanCreate: read from a shared service
  canCreate = inject(AuthStore).role() !== 'team_member';
  // Get a shared service (dependency injection)
  private api = inject(ProjectService);
  query: Query = {};
  // Screen value: the view updates when it changes
  total = signal(0);

  // IsAdmin: read from a shared service
  isAdmin = inject(AuthStore).role() === 'org_admin';
  // Screen value: the view updates when it changes
  managers = signal<{ id: number; name: string; role: string }[]>([]);
  // Screen value: the view updates when it changes
  projects = signal<Project[]>([]);
  // Screen value: the view updates when it changes
  loading = signal(true);
  // Screen value: the view updates when it changes
  error = signal('');
  // Screen value: the view updates when it changes
  saving = signal(false);
  problem = problem;

  // Form: read from a shared service
  form = inject(FormBuilder).nonNullable.group({
    // Input name with its rules
    name: ['', [Validators.required, title]], description: '', priority: 'medium', start: '', end: '',
    manager: ['', this.isAdmin ? Validators.required : []],   // Input manager with its rules
  }, { validators: datesInOrder('start', 'end') });

  // Runs when the component is created
  constructor() {
    // Check the condition
    if (this.isAdmin) {
      // Call the service: people
      this.data.people<{ id: number; name: string; role: string }>()

        // Send the request and wait for the reply
        .subscribe((r) => this.managers.set(r.data.filter((u) => u.role === 'project_manager')));
    }
  }
  private toTime = (day: string) => (day ? `${day}T00:00:00Z` : undefined);

  // Get the project list
  load() {
    // Call the API; subscribe starts the request
    this.api.list(this.query).subscribe({
      // When it succeeds
      next: (r) => { this.projects.set(r.data); this.total.set(r.total); this.loading.set(false); },

      // When it fails
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
  statuses = ['planning', 'active', 'on_hold', 'completed', 'archived'];
  // Screen value: the view updates when it changes
  editing = signal<Project | undefined>(undefined);
  // Save the edited values
  save(id: number, fields: object, start: string, end: string) {
    // Keep body
    const body = { ...fields, start_date: this.toTime(start), end_date: this.toTime(end), clear_start_date: !start, clear_end_date: !end };
    // Clear the old error
    this.error.set('');

    // Check the condition
    if (!(fields as { name: string }).name.trim()) return this.error.set('Project name is required.');

    // Check the condition
    if (start && end && end < start) return this.error.set('End date cannot be before the start date.');
    // Call the API; subscribe starts the request
    this.api.update(id, body).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  // Delete a record
  remove(p: Project) {
    // Ask before deleting
    if (!confirm(`Delete project "${p.name}"?`)) return;
    // Clear the old error
    this.error.set('');
    // Call the API; subscribe starts the request
    this.api.delete(p.id).subscribe({ next: () => this.load(), error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)) });
  }
  // Create a project
  create() {
    // Check the condition
    if (this.saving()) return; // ignore a second submit while the first is still running

    // Update saving on screen
    this.saving.set(true);
    // Clear the old error
    this.error.set('');
    // Read the form values
    const { start, end, manager, ...rest } = this.form.getRawValue();

    // Keep body
    const body = { ...rest, name: rest.name.trim(), start_date: this.toTime(start), end_date: this.toTime(end), manager_id: manager ? +manager : undefined };
    // Call the API; subscribe starts the request
    this.api.create(body).subscribe({
      next: () => { this.saving.set(false); this.form.reset(); this.load(); },   // When it succeeds

      // When it fails
      error: (e: HttpErrorResponse) => { this.saving.set(false); this.error.set(errorMessage(e)); },
    });
  }
}
