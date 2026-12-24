// Imports
import { Dialog } from '../../shared/dialog';
import { DataTable } from '../../shared/data-table';
import { ResetPassword } from '../../shared/reset-password';
import { ChangeDetectionStrategy } from '@angular/core';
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

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-users',                             // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed

  // Things the template uses
  imports: [Dialog, DataTable, ResetPassword, PasswordToggle, ReactiveFormsModule, ListBar, StatusLabelPipe],
  template: `
    <!-- Heading -->
    <h1>People</h1>
    <!-- Opens the add popup -->
    <button class="new" (click)="d.showModal()">+ Add person</button>
    <!-- Popup window -->
    <app-dialog #d heading="Add person">
    <!-- Form: (ngSubmit) runs when submitted -->
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      <!-- Small note -->
      
      <!-- Input box -->
      <input formControlName="name" placeholder="Full name *" />
      @if (problem(form.controls.name, 'Name'); as message) { <small class="error">{{ message }}</small> }
      <!-- Input box -->
      <input formControlName="email" type="email" placeholder="Email *" />
      @if (problem(form.controls.email, 'Email'); as message) { <small class="error">{{ message }}</small> }
      <!-- Uses the password-toggle component -->
      <app-password-toggle><input formControlName="password" type="password" placeholder="Password (8+, letters and numbers) *" autocomplete="new-password" /></app-password-toggle>
      @if (problem(form.controls.password, 'Password'); as message) { <small class="error">{{ message }}</small> }
      <!-- Uses the password-toggle component -->
      <app-password-toggle><input formControlName="confirm_password" type="password" placeholder="Confirm password *" autocomplete="new-password" /></app-password-toggle>
      @if (form.controls.confirm_password.value && form.hasError('passwordMismatch')) { <small class="error">Passwords do not match.</small> }
      <!-- Dropdown list -->
      <select formControlName="role">
        <!-- One choice -->
        <option value="team_member">Team Member</option>
        <!-- One choice -->
        <option value="project_manager">Project Manager</option>
        <!-- One choice -->
        <option value="org_admin">Organization Admin</option>
      </select>
      <!-- Button; (click) runs a function -->
      <button [disabled]="form.invalid">Add person</button>
      <!-- Button; (click) runs a function -->
      <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <!-- Search, filter, sort and paging bar -->
    <app-list-bar [sorts]="['name', 'email', 'role', 'created_at']" filterKey="role"
      [filterOptions]="['org_admin', 'project_manager', 'team_member']" [total]="total()" (changed)="query = $event; load()" />
    <!-- Shared table -->
    <app-data-table [rows]="users()" [headers]="[\'Name\', \'Email\', \'Role\', \'Actions\']" empty="No people match.">
      <ng-template let-u>
          <!-- Table cell -->
          <td>{{ u.name }}</td><td>{{ u.email }}</td><td>{{ u.role | statusLabel }}</td>
          <!-- Table cell -->
          <td>
            <!-- Box that groups things -->
            <div class="user-actions"><button type="button" class="ghost" (click)="edit(u)">Edit name</button>
            <!-- Show only if true -->
            @if (u.id !== me) {
              <!-- Dropdown list -->
              <select aria-label="Role" (change)="update(u, { role: $any($event.target).value })">
                <!-- Repeat for each item -->
                @for (r of ['org_admin', 'project_manager', 'team_member']; track r) { <option [value]="r" [selected]="r === u.role">{{ r | statusLabel }}</option> }
              </select>
              @if (u.role === 'project_manager' || u.role === 'team_member') { <app-reset-password [userId]="u.id" [name]="u.name" /> }
              <!-- Button; (click) runs a function -->
              <button class="toggle" (click)="toggle(u)">{{ u.is_active ? 'Deactivate' : 'Activate' }}</button>
            }
          </div></td>
        </ng-template>
    </app-data-table>
  `,
})

// The users class
export class Users {
  // Get a shared service (dependency injection)
  private api = inject(UserService);
  query: Query = {};
  // Screen value: the view updates when it changes
  total = signal(0);

  // Me: read from a shared service
  me = inject(AuthStore).user()?.id;
  // Screen value: the view updates when it changes
  users = signal<User[]>([]);
  // Screen value: the view updates when it changes
  error = signal('');
  problem = problem;

  // Form: read from a shared service
  form = inject(FormBuilder).nonNullable.group({
    name: ['', [Validators.required, personName]],        // Input name with its rules
    email: ['', [Validators.required, email]],            // Input email with its rules
    password: ['', [Validators.required, newPassword]],   // Input password with its rules
    confirm_password: ['', Validators.required],          // Input confirm password with its rules
    role: 'team_member',
  }, { validators: passwordsMatch('password', 'confirm_password') });
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  // Get the people list
  load() {
    // Call the API; subscribe starts the request
    this.api.list(this.query).subscribe({ next: (r) => { this.users.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  // Save a new record
  create() {
    // Clear the old error
    this.error.set('');
    // Read the form values
    const { confirm_password, ...body } = this.form.getRawValue();
    // Call the API; subscribe starts the request
    this.api.create({ ...body, name: body.name.trim(), email: body.email.trim() }).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  // Edit the name
  edit(u: User) {
    // Keep name
    const name = prompt('Name', u.name)?.trim();

    // Check the condition
    if (name === undefined) return;

    // Keep invalid
    const invalid = personName(new FormControl(name));

    // Check the condition
    if (!name || invalid) this.error.set(invalid?.['rule'] ?? 'Name is required.');
    else this.update(u, { name });
  }
  // Send changes
  update(u: User, body: object) {
    // Call the API; subscribe starts the request
    this.api.update(u.id, body).subscribe({ next: () => this.load(), error: this.fail });
  }
  // Activate or deactivate a person
  toggle(u: User) {
    // Call the API; subscribe starts the request
    this.api.update(u.id, { is_active: !u.is_active }).subscribe({ next: () => this.load(), error: this.fail });
  }
}
