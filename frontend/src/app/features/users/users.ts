import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Page } from '../../core/api.models';
import { User } from '../../core/auth.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

@Component({
  selector: 'app-users',
  imports: [ReactiveFormsModule],
  template: `
    <h1>People</h1>
    <button class="new" (click)="d.showModal()">+ Add person</button>
    <dialog #d aria-label="Add person">
    <h2>Add person</h2>
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      <input formControlName="name" placeholder="Name" />
      <input formControlName="email" placeholder="Email" />
      <input formControlName="password" type="password" placeholder="Password (8+ characters)" />
      <select formControlName="role">
        <option value="team_member">Team Member</option>
        <option value="project_manager">Project Manager</option>
        <option value="org_admin">Organization Admin</option>
      </select>
      <button [disabled]="form.invalid">Add person</button>
      <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </dialog>
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <table>
      @for (u of users(); track u.id) {
        <tr>
          <td>{{ u.name }}</td><td>{{ u.email }}</td><td>{{ u.role }}</td>
          <td>
            @if (u.id !== me) {
              <button (click)="toggle(u)">{{ u.is_active ? 'Deactivate' : 'Activate' }}</button>
            }
          </td>
        </tr>
      } @empty { <tr><td>No people to show.</td></tr> }
    </table>
  `,
})
export class Users {
  private http = inject(HttpClient);
  me = inject(AuthStore).user()?.id;
  users = signal<User[]>([]);
  error = signal('');
  form = inject(FormBuilder).nonNullable.group({
    name: ['', Validators.required],
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.minLength(8)]],
    role: 'team_member',
  });
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  constructor() { this.load(); }
  load() {
    this.http.get<Page<User>>('/api/users?page_size=100').subscribe({ next: (r) => this.users.set(r.data), error: this.fail });
  }
  create() {
    this.error.set('');
    this.http.post('/api/users', this.form.getRawValue()).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  toggle(u: User) {
    this.http.patch(`/api/users/${u.id}`, { is_active: !u.is_active }).subscribe({ next: () => this.load(), error: this.fail });
  }
}
