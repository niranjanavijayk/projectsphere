import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { Page, Project } from '../../core/api.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

@Component({
  selector: 'app-projects',
  imports: [ReactiveFormsModule, RouterLink],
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
          <button type="button" (click)="save(p.id, { name: name.value, description: about.value, status: status.value }); e.close()">Save changes</button>
          <button type="button" class="ghost" (click)="e.close()">Cancel</button>
        </p>
      }
    </dialog>
    <div class="stats">
      @for (p of projects(); track p.id) {
        <div>
          <h2><a [routerLink]="['/tasks']" [queryParams]="{ project: p.id }">{{ p.name }}</a></h2>
          <p>{{ p.description }}</p>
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
  projects = signal<Project[]>([]);
  loading = signal(true);
  error = signal('');
  form = inject(FormBuilder).nonNullable.group({ name: ['', Validators.required], description: '', priority: 'medium' });

  constructor() { this.load(); }

  load(q = '') {
    this.http.get<Page<Project>>('/api/projects', { params: { q, page_size: 100 } }).subscribe({
      next: (r) => { this.projects.set(r.data); this.loading.set(false); },
      error: (e: HttpErrorResponse) => { this.error.set(errorMessage(e)); this.loading.set(false); },
    });
  }
  statuses = ['planning', 'active', 'on_hold', 'completed', 'archived'];
  editing = signal<Project | undefined>(undefined);
  save(id: number, body: object) {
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
    this.http.post('/api/projects', this.form.getRawValue()).subscribe({
      next: () => { this.form.reset(); this.load(); },
      error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)),
    });
  }
}
