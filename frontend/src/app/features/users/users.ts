import { ResetPassword } from '../../shared/reset-password';
import { ChangeDetectionStrategy } from '@angular/core';
import { EmptyState } from '../../shared/ui';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, FormControl, ReactiveFormsModule, Validators } from '@angular/forms';
import { User } from '../../core/auth.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';
import { Query, UserService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';
import { email, newPassword, personName, problem } from '../../shared/validation';
import { PasswordToggle, passwordsMatch } from '../../shared/password';
import { StatusLabelPipe } from '../../shared/pipes';

@Component({
  selector: 'app-users',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ResetPassword, EmptyState, PasswordToggle, ReactiveFormsModule, ListBar, StatusLabelPipe],
  template: `
    <h1>People</h1>
    <button class="new" (click)="d.showModal()">+ Add person</button>
    <dialog #d aria-label="Add person">
    <h2>Add person</h2>
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      <small>* required</small>
      <input formControlName="name" placeholder="Full name *" />
      @if (problem(form.controls.name, 'Name'); as message) { <small class="error">{{ message }}</small> }
      <input formControlName="email" type="email" placeholder="Email *" />
      @if (problem(form.controls.email, 'Email'); as message) { <small class="error">{{ message }}</small> }
      <app-password-toggle><input formControlName="password" type="password" placeholder="Password (8+, letters and numbers) *" autocomplete="new-password" /></app-password-toggle>
      @if (problem(form.controls.password, 'Password'); as message) { <small class="error">{{ message }}</small> }
      <app-password-toggle><input formControlName="confirm_password" type="password" placeholder="Confirm password *" autocomplete="new-password" /></app-password-toggle>
      @if (form.controls.confirm_password.value && form.hasError('passwordMismatch')) { <small class="error">Passwords do not match.</small> }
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
    <app-list-bar [sorts]="['name', 'email', 'role', 'created_at']" filterKey="role"
      [filterOptions]="['org_admin', 'project_manager', 'team_member']" [total]="total()" (changed)="query = $event; load()" />
    <table><tr><th>Name</th><th>Email</th><th>Role</th><th>Actions</th></tr>
      @for (u of users(); track u.id) {
        <tr>
          <td>{{ u.name }}</td><td>{{ u.email }}</td><td>{{ u.role | statusLabel }}</td>
          <td>
            <div class="user-actions"><button type="button" class="ghost" (click)="edit(u)">Edit name</button>
            @if (u.id !== me) {
              <select aria-label="Role" (change)="update(u, { role: $any($event.target).value })">
                @for (r of ['org_admin', 'project_manager', 'team_member']; track r) { <option [value]="r" [selected]="r === u.role">{{ r | statusLabel }}</option> }
              </select>
              @if (u.role === 'project_manager' || u.role === 'team_member') { <app-reset-password [userId]="u.id" [name]="u.name" /> }
              <button class="toggle" (click)="toggle(u)">{{ u.is_active ? 'Deactivate' : 'Activate' }}</button>
            }
          </div></td>
        </tr>
      } @empty { <tr><td><app-empty-state message="No people match." /></td></tr> }
    </table>
  `,
})
export class Users {
  private api = inject(UserService);
  query: Query = {};
  total = signal(0);
  me = inject(AuthStore).user()?.id;
  users = signal<User[]>([]);
  error = signal('');
  problem = problem;
  form = inject(FormBuilder).nonNullable.group({
    name: ['', [Validators.required, personName]],
    email: ['', [Validators.required, email]],
    password: ['', [Validators.required, newPassword]],
    confirm_password: ['', Validators.required],
    role: 'team_member',
  }, { validators: passwordsMatch('password', 'confirm_password') });
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  load() {
    this.api.list(this.query).subscribe({ next: (r) => { this.users.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  create() {
    this.error.set('');
    const { confirm_password, ...body } = this.form.getRawValue();
    this.api.create({ ...body, name: body.name.trim(), email: body.email.trim() }).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  edit(u: User) {
    const name = prompt('Name', u.name)?.trim();
    if (name === undefined) return;
    const invalid = personName(new FormControl(name));
    if (!name || invalid) this.error.set(invalid?.['rule'] ?? 'Name is required.');
    else this.update(u, { name });
  }
  update(u: User, body: object) {
    this.api.update(u.id, body).subscribe({ next: () => this.load(), error: this.fail });
  }
  toggle(u: User) {
    this.api.update(u.id, { is_active: !u.is_active }).subscribe({ next: () => this.load(), error: this.fail });
  }
}
