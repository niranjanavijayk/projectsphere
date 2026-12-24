// Imports
import { Dialog } from '../../shared/dialog';
import { DataTable } from '../../shared/data-table';
import { ResetPassword } from '../../shared/reset-password';
import { ChangeDetectionStrategy } from '@angular/core';
import { StatusBadge } from '../../shared/ui';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, ValidatorFn, Validators } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Query, Tenant, TenantService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';
import { email, newPassword, orgCode, personName, problem, title } from '../../shared/validation';
import { PasswordToggle, passwordsMatch } from '../../shared/password';

// Keep fields
const FIELDS = [
  ['name', 'Organization name'], ['code', 'Short code'], ['contact_email', 'Contact email'],
  ['org_admin_name', 'Admin name'], ['org_admin_email', 'Admin email'], ['org_admin_password', 'Admin password (8+)'],
  ['confirm_password', 'Confirm admin password'],
];

// Keep rules
const RULES: Record<string, ValidatorFn> = {
  name: title, code: orgCode, contact_email: email, org_admin_name: personName,
  org_admin_email: email, org_admin_password: newPassword,
};

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-tenants',                           // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed

  // Things the template uses
  imports: [Dialog, DataTable, ResetPassword, PasswordToggle, StatusBadge, ReactiveFormsModule, ListBar],
  template: `
    <!-- Heading -->
    <h1>Organizations</h1>
    <!-- Opens the add popup -->
    <button class="new" (click)="d.showModal()">+ Add organization</button>
    <!-- Popup window -->
    <app-dialog #d heading="Add organization">
    <!-- Form: (ngSubmit) runs when submitted -->
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      <!-- Small note -->
      
      <!-- Repeat for each item -->
      @for (f of fields; track f[0]) {
        <!-- Show only if true -->
        @if (f[0].endsWith('password')) {
          <!-- Uses the password-toggle component -->
          <app-password-toggle><input type="password" [formControlName]="f[0]" [placeholder]="f[1] + ' *'" autocomplete="new-password" /></app-password-toggle>
        <!-- Otherwise -->
        } @else {
          <!-- Input box -->
          <input [formControlName]="f[0]" [placeholder]="f[1] + ' *'" />
        }
        @if (problem(form.controls[f[0]], f[1]); as message) { <small class="error">{{ message }}</small> }
      }
      @if (form.controls['confirm_password'].value && form.hasError('passwordMismatch')) { <small class="error">Passwords do not match.</small> }
      <!-- Button; (click) runs a function -->
      <button [disabled]="form.invalid">Add organization</button>
      <!-- Button; (click) runs a function -->
      <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </app-dialog>
    <!-- Show the error message, if any -->
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    @if (supportMessage()) { <p role="status">{{ supportMessage() }}</p> }
    <!-- Search, filter, sort and paging bar -->
    <app-list-bar [sorts]="['name', 'created_at']" filterKey="status" [filterOptions]="['active', 'inactive']"
      [total]="total()" (changed)="query = $event; load()" />
    <!-- Shared table -->
    <app-data-table [rows]="tenants()" empty="No organizations match.">
      <ng-template let-t>
          <!-- Table cell -->
          <td>{{ t.name }}</td><td>{{ t.code }}</td><td><app-status-badge [status]="t.status" /></td>
          <!-- Table cell -->
          <td><app-reset-password [tenantId]="t.id" [name]="t.name" /></td>
          <!-- Table cell -->
          <td><button (click)="toggle(t)">{{ t.status === 'active' ? 'Deactivate' : 'Activate' }}</button></td>
          <!-- Table cell -->
          <td><button type="button" (click)="supportView(t)">Support view</button></td>
        </ng-template>
    </app-data-table>
  `,
})

// The tenants class
export class Tenants {
  // Get a shared service (dependency injection)
  private api = inject(TenantService);
  query: Query = {};
  // Screen value: the view updates when it changes
  total = signal(0);
  fields = FIELDS;
  problem = problem;
  form = new FormGroup(
    Object.fromEntries(FIELDS.map(([key]) => [key, new FormControl('', {
      nonNullable: true,
      validators: RULES[key] ? [Validators.required, RULES[key]] : [Validators.required],
    })])),
    { validators: passwordsMatch('org_admin_password', 'confirm_password') },
  );
  // Screen value: the view updates when it changes
  tenants = signal<Tenant[]>([]);
  // Screen value: the view updates when it changes
  error = signal('');
  // Screen value: the view updates when it changes
  supportMessage = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  // Fetch data and show it
  load() {
    // Call the API; subscribe starts the request
    this.api.list(this.query).subscribe({ next: (r) => { this.tenants.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  // Save a new record
  create() {
    // Clear the old error
    this.error.set('');
    // Read the form values
    const { confirm_password, ...body } = this.form.getRawValue();
    // Call the API; subscribe starts the request
    this.api.create(Object.fromEntries(Object.entries(body).map(([k, v]) => [k, k === 'org_admin_password' ? v : v.trim()]))).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  // Switch on or off
  toggle(t: Tenant) {
    // Call the service: set active
    this.api.setActive(t.id, t.status !== 'active')

      // Send the request and wait for the reply
      .subscribe({ next: () => this.load(), error: this.fail });
  }

  // Support view
  supportView(t: Tenant) {
    // Update support message on screen
    this.supportMessage.set('');
    // Call the API; subscribe starts the request
    this.api.supportStatus(t.id).subscribe({
      // When it succeeds
      next: (status) => {
        // Check the condition
        if (!status.active) {
          // Update support message on screen
          this.supportMessage.set(`No active support grant for ${t.name}.`);

          // Return the result
          return;
        }
        // Call the API; subscribe starts the request
        this.api.supportView(t.id).subscribe({
          // When it succeeds
          next: (view) => this.supportMessage.set(
            `${view.tenant.name}: ${view.user_count} users, ${view.project_count} projects, ${view.task_count} tasks.`,
          ),
          error: this.fail,   // When it fails
        });
      },
      error: this.fail,   // When it fails
    });
  }
}
