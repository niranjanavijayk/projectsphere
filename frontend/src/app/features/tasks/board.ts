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

@Component({
  selector: 'app-board',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [Dialog, ReactiveFormsModule, TaskDetail, ListBar],
  template: `
    <h1>Task board</h1>
    @if (projectId && canManage) {
      <button class="new" (click)="d.showModal()">+ New task</button>
    <app-dialog #d heading="New task">
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
        <small>* required</small>
        <input formControlName="title" placeholder="Task title *" maxlength="250" />
        @if (problem(form.controls.title, 'Task title'); as message) { <small class="error">{{ message }}</small> }
        <select formControlName="priority">
          <option>low</option><option>medium</option><option>high</option><option>critical</option>
        </select>
        <input type="date" formControlName="due" aria-label="Due date" [min]="minDate" />
        @if (problem(form.controls.due, 'Due date'); as message) { <small class="error">{{ message }}</small> }
        <select formControlName="assignee" aria-label="Assignee">
          <option value="">Unassigned</option>
          @for (m of members(); track m.user_id) { <option [value]="m.user_id">{{ m.name }}</option> }
        </select>
        <button [disabled]="form.invalid">Add task</button>
        <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
      @if (people().length) {
        <p class="row">
          <select #u aria-label="Person">
            @for (p of people(); track p.id) { <option [value]="p.id">{{ p.name }}</option> }
          </select>
          <button (click)="addMember(+u.value)">Add to project</button>
        </p>
      }
    } @else if (canManage) { <p>Open a project from Projects to add tasks.</p> }
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }

    <dialog #detail class="task-dialog" aria-label="Task details" (close)="selected.set(undefined)">
      @if (selected(); as task) {
        <div class="top">
          <h2>{{ task.title }}</h2>
          <button type="button" class="ghost" aria-label="Close" (click)="detail.close()">✕</button>
        </div>
        @if (canManage) {
          <div class="line">
            <input #title aria-label="Title" [value]="task.title" />
            <button type="button" (click)="rename(task, title.value); detail.close()">Save title</button>
          </div>
        }
        <app-task-detail [taskId]="task.id" />
        @if (canManage) {
          <footer>
            <button type="button" class="ghost danger" (click)="remove(task); detail.close()">Delete task</button>
          </footer>
        }
      }
    </dialog>

    <app-list-bar [sorts]="['created_at', 'title', 'due_date', 'status']" filterKey="priority"
      [filterOptions]="['low', 'medium', 'high', 'critical']" [total]="total()" (changed)="query = $event; load()" />
    <div class="kanban">
      @for (col of columns; track col) {
        <section (dragover)="$event.preventDefault()" (drop)="drop(col)">
          <h3>{{ col.replace('_', ' ') }}</h3>
          @for (t of tasks(); track t.id) {
            @if (t.status === col) {
              <article draggable="true" (dragstart)="dragged = t" [class.overdue]="t.overdue">
                <strong>{{ t.title }}</strong>
                <button type="button" class="ghost" (click)="selected.set(t); detail.showModal()">Comments and files</button>
                <span class="tag">{{ t.priority }}</span>
                @if (t.overdue) { <span class="tag">overdue</span> }
                <select aria-label="Status" (change)="move(t, $any($event.target).value)">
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
export class Board {
  private data = inject(DataService);
  private role = inject(AuthStore).role();
  private api = inject(TaskService);
  query: Query = {};
  total = signal(0);
  canManage = this.role !== 'team_member';
  projectId = inject(ActivatedRoute).snapshot.queryParamMap.get('project');
  columns = ['todo', 'in_progress', 'in_review', 'done'];
  tasks = signal<Task[]>([]);
  members = signal<Member[]>([]);
  people = signal<{ id: number; name: string }[]>([]);
  error = signal('');
  dragged?: Task;
  selected = signal<Task | undefined>(undefined);
  form = inject(FormBuilder).nonNullable.group({ title: ['', [Validators.required, title]], priority: 'medium', due: ['', notPast], assignee: '' });
  problem = problem;
  minDate = today();

  constructor() {
    if (this.projectId && this.canManage) {
      this.loadMembers();
      this.data.people<{ id: number; name: string }>().subscribe((r) => this.people.set(r.data));
    }
  }

  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  load() {
    this.api.list(this.projectId, this.query).subscribe({ next: (r) => { this.tasks.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  loadMembers() {
    this.data.members(this.projectId!)
      .subscribe((r) => this.members.set(Array.isArray(r) ? r : r.data));
  }
  addMember(user_id: number) {
    this.error.set('');
    this.data.addMember(this.projectId!, user_id).subscribe({ next: () => this.loadMembers(), error: this.fail });
  }
  create() {
    this.error.set('');
    const { title, priority, due, assignee } = this.form.getRawValue();
    const body = {
      title: title.trim(),
      priority,
      due_date: due ? `${due}T00:00:00Z` : null,
      assignee_id: assignee ? Number(assignee) : null,
    };
    this.api.create(this.projectId!, body).subscribe({
      next: () => { this.form.reset(); this.load(); },
      error: this.fail,
    });
  }
  rename(task: Task, title: string) {
    this.error.set('');
    if (!title.trim()) return this.error.set('Task title is required.');
    this.api.update(task.id, { title: title.trim() }).subscribe({ next: () => this.load(), error: this.fail });
  }
  remove(task: Task) {
    if (!confirm(`Delete task "${task.title}"?`)) return;
    this.error.set('');
    this.api.delete(task.id).subscribe({ next: () => this.load(), error: this.fail });
  }
  drop(status: string) {
    if (this.dragged) this.move(this.dragged, status);
    this.dragged = undefined;
  }
  move(task: Task, status: string) {
    if (task.status === status) return;
    this.error.set('');
    // The API decides who may move a task; reload either way so the board stays true.
    this.api.update(task.id, { status }).subscribe({
      next: () => this.load(),
      error: (e: HttpErrorResponse) => { this.fail(e); this.load(); },
    });
  }
}
