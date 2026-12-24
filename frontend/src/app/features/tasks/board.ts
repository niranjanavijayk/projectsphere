// Imports
import { Dialog } from '../../shared/dialog';
import { DataService } from '../../core/services/data.service';
import { ChangeDetectionStrategy } from '@angular/core';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute } from '@angular/router';
import { Member, Page, Task } from '../../core/api.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';
import { Query, TaskService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';
import { TaskDetail } from './task-detail';
import { notPast, problem, title, today } from '../../shared/validation';

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-board',                                         // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,               // Redraw only when needed
  imports: [Dialog, ReactiveFormsModule, TaskDetail, ListBar],   // Things the template uses
  template: `
    <!-- Heading -->
    <h1>Task board</h1>
    <!-- Show only if true -->
    @if (projectId && canManage) {
      <!-- Opens the add popup -->
      <button class="new" (click)="d.showModal()">+ New task</button>
    <!-- Popup window -->
    <app-dialog #d heading="New task">
    <!-- Form: (ngSubmit) runs when submitted -->
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
        <!-- Small note -->
        
        <!-- Input box -->
        <input formControlName="title" placeholder="Task title *" maxlength="250" />
        @if (problem(form.controls.title, 'Task title'); as message) { <small class="error">{{ message }}</small> }
        <!-- Dropdown list -->
        <select formControlName="priority">
          <!-- One choice -->
          <option>low</option><option>medium</option><option>high</option><option>critical</option>
        </select>
        <!-- Input box -->
        <input type="date" formControlName="due" aria-label="Due date" [min]="minDate" />
        @if (problem(form.controls.due, 'Due date'); as message) { <small class="error">{{ message }}</small> }
        <!-- Dropdown list -->
        <select formControlName="assignee" aria-label="Assignee">
          <!-- One choice -->
          <option value="">Unassigned</option>
          <!-- Repeat for each item -->
          @for (m of members(); track m.user_id) { <option [value]="m.user_id">{{ m.name }}</option> }
        </select>
        <!-- Button; (click) runs a function -->
        <button [disabled]="form.invalid">Add task</button>
        <!-- Button; (click) runs a function -->
        <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
      <!-- Show only if true -->
      @if (people().length) {
        <!-- Line of text -->
        <p class="row">
          <!-- Dropdown list -->
          <select #u aria-label="Person">
            <!-- Repeat for each item -->
            @for (p of people(); track p.id) { <option [value]="p.id">{{ p.name }}</option> }
          </select>
          <!-- Button; (click) runs a function -->
          <button (click)="addMember(+u.value)">Add to project</button>
        </p>
      }
    } @else if (canManage) { <p>Open a project from Projects to add tasks.</p> }
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }

    <!-- Popup window -->
    <dialog #detail class="task-dialog" aria-label="Task details" (close)="selected.set(undefined)">
      <!-- Show only if true -->
      @if (selected(); as task) {
        <!-- Box that groups things -->
        <div class="top">
          <!-- Heading -->
          <h2>{{ task.title }}</h2>
          <!-- Button; (click) runs a function -->
          <button type="button" class="ghost" aria-label="Close" (click)="detail.close()">✕</button>
        </div>
        <!-- Show only if true -->
        @if (canManage) {
          <!-- Box that groups things -->
          <div class="line">
            <!-- Input box -->
            <input #title aria-label="Title" [value]="task.title" />
            <!-- Button; (click) runs a function -->
            <button type="button" (click)="rename(task, title.value); detail.close()">Save title</button>
          </div>
        }
        <!-- Comments and files of the chosen task -->
        <app-task-detail [taskId]="task.id" />
        <!-- Show only if true -->
        @if (canManage) {
          <footer>
            <!-- Button; (click) runs a function -->
            <button type="button" class="ghost danger" (click)="remove(task); detail.close()">Delete task</button>
          </footer>
        }
      }
    </dialog>

    <app-list-bar [sorts]="['created_at', 'title', 'due_date', 'status']" filterKey="priority"
      [filterOptions]="['low', 'medium', 'high', 'critical']" [total]="total()" (changed)="query = $event; load()" />
    <!-- Task board columns -->
    <div class="kanban">
      <!-- Repeat for each item -->
      @for (col of columns; track col) {
        <!-- Section of the page -->
        <section (dragover)="$event.preventDefault()" (drop)="drop(col)">
          <!-- Heading -->
          <h3>{{ col.replace('_', ' ') }}</h3>
          <!-- Repeat for each item -->
          @for (t of tasks(); track t.id) {
            <!-- Show only if true -->
            @if (t.status === col) {
              <!-- One card -->
              <article draggable="true" (dragstart)="dragged = t" [class.overdue]="t.overdue">
                <!-- Bold text -->
                <strong>{{ t.title }}</strong>
                <!-- Button; (click) runs a function -->
                <button type="button" class="ghost" (click)="selected.set(t); detail.showModal()">Comments and files</button>
                <!-- Small text -->
                <span class="tag">{{ t.priority }}</span>
                @if (t.overdue) { <span class="tag">overdue</span> }
                <!-- Dropdown list -->
                <select aria-label="Status" (change)="move(t, $any($event.target).value)">
                  <!-- Repeat for each item -->
                  @for (s of columns; track s) { <option [value]="s" [selected]="s === t.status">{{ s }}</option> }
                </select>
              </article>
            }
          }
        </section>
      }
    </div>
  `,
})

// The board class
export class Board {
  // Get a shared service (dependency injection)
  private data = inject(DataService);
  // Get a shared service (dependency injection)
  private role = inject(AuthStore).role();
  // Get a shared service (dependency injection)
  private api = inject(TaskService);
  query: Query = {};
  // Screen value: the view updates when it changes
  total = signal(0);
  canManage = this.role !== 'team_member';

  // ProjectId: read from a shared service
  projectId = inject(ActivatedRoute).snapshot.queryParamMap.get('project');
  columns = ['todo', 'in_progress', 'in_review', 'done'];
  // Screen value: the view updates when it changes
  tasks = signal<Task[]>([]);
  // Screen value: the view updates when it changes
  members = signal<Member[]>([]);
  // Screen value: the view updates when it changes
  people = signal<{ id: number; name: string }[]>([]);
  // Screen value: the view updates when it changes
  error = signal('');
  dragged?: Task;
  // Screen value: the view updates when it changes
  selected = signal<Task | undefined>(undefined);
  // New task form
  form = inject(FormBuilder).nonNullable.group({ title: ['', [Validators.required, title]], priority: 'medium', due: ['', notPast], assignee: '' });
  problem = problem;
  minDate = today();

  // Runs when the component is created
  constructor() {
    // Check the condition
    if (this.projectId && this.canManage) {
      // Run load members
      this.loadMembers();
      // Call the API; subscribe starts the request
      this.data.people<{ id: number; name: string }>().subscribe((r) => this.people.set(r.data));
    }
  }

  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  // Get tasks from the API
  load() {
    // Call the API; subscribe starts the request
    this.api.list(this.projectId, this.query).subscribe({ next: (r) => { this.tasks.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  // Get project members
  loadMembers() {
    // Call the service: members
    this.data.members(this.projectId!)

      // Send the request and wait for the reply
      .subscribe((r) => this.members.set(Array.isArray(r) ? r : r.data));
  }
  // Add a person to the project
  addMember(user_id: number) {
    // Clear the old error
    this.error.set('');
    // Call the API; subscribe starts the request
    this.data.addMember(this.projectId!, user_id).subscribe({ next: () => this.loadMembers(), error: this.fail });
  }
  // Send the new task to the API
  create() {
    // Clear the old error
    this.error.set('');
    // Read the form values
    const { title, priority, due, assignee } = this.form.getRawValue();

    // Keep body
    const body = {
      title: title.trim(),
      priority,
      due_date: due ? `${due}T00:00:00Z` : null,
      assignee_id: assignee ? Number(assignee) : null,
    };
    // Call the API; subscribe starts the request
    this.api.create(this.projectId!, body).subscribe({
      next: () => { this.form.reset(); this.load(); },   // When it succeeds
      error: this.fail,                                  // When it fails
    });
  }
  // Save a new title
  rename(task: Task, title: string) {
    // Clear the old error
    this.error.set('');

    // Check the condition
    if (!title.trim()) return this.error.set('Task title is required.');
    // Call the API; subscribe starts the request
    this.api.update(task.id, { title: title.trim() }).subscribe({ next: () => this.load(), error: this.fail });
  }
  // Change a task status
  remove(task: Task) {
    // Ask before deleting
    if (!confirm(`Delete task "${task.title}"?`)) return;
    // Clear the old error
    this.error.set('');
    // Call the API; subscribe starts the request
    this.api.delete(task.id).subscribe({ next: () => this.load(), error: this.fail });
  }
  // Drag and drop between columns
  drop(status: string) {
    // Check the condition
    if (this.dragged) this.move(this.dragged, status);
    this.dragged = undefined;
  }

  // Move
  move(task: Task, status: string) {
    // Check the condition
    if (task.status === status) return;
    // Clear the old error
    this.error.set('');
    // The API decides who may move a task; reload either way so the board stays true.
    this.api.update(task.id, { status }).subscribe({
      next: () => this.load(),                                           // When it succeeds
      error: (e: HttpErrorResponse) => { this.fail(e); this.load(); },   // When it fails
    });
  }
}
