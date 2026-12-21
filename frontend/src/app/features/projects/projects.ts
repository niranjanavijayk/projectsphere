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
    <div class="stats">
      @for (p of projects(); track p.id) {
        <div>
          <h2><a [routerLink]="['/tasks']" [queryParams]="{ project: p.id }">{{ p.name }}</a></h2>
          <p>{{ p.description }}</p>
          <span class="tag">{{ p.status }}</span> <span class="tag">{{ p.priority }}</span>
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
  create() {
    this.error.set('');
    this.http.post('/api/projects', this.form.getRawValue()).subscribe({
      next: () => { this.form.reset(); this.load(); },
      error: (e: HttpErrorResponse) => this.error.set(errorMessage(e)),
    });
  }
}
