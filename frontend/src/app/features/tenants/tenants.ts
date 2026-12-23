import { ResetPassword } from '../../shared/reset-password';
import { ChangeDetectionStrategy } from '@angular/core';
import { EmptyState, StatusBadge } from '../../shared/ui';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, ValidatorFn, Validators } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Query, Tenant, TenantService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';
import { email, newPassword, orgCode, personName, problem, title } from '../../shared/validation';
import { PasswordToggle, passwordsMatch } from '../../shared/password';

const FIELDS = [
  ['name', 'Organization name'], ['code', 'Short code'], ['contact_email', 'Contact email'],
  ['org_admin_name', 'Admin name'], ['org_admin_email', 'Admin email'], ['org_admin_password', 'Admin password (8+)'],
  ['confirm_password', 'Confirm admin password'],
];
const RULES: Record<string, ValidatorFn> = {
  name: title, code: orgCode, contact_email: email, org_admin_name: personName,
  org_admin_email: email, org_admin_password: newPassword,
};

@Component({
  selector: 'app-tenants',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ResetPassword, EmptyState, PasswordToggle, StatusBadge, ReactiveFormsModule, ListBar],
  template: `
    <h1>Organizations</h1>
    <button class="new" (click)="d.showModal()">+ Add organization</button>
    <dialog #d aria-label="Add organization">
    <h2>Add organization</h2>
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      <small>* required</small>
      @for (f of fields; track f[0]) {
        @if (f[0].endsWith('password')) {
          <app-password-toggle><input type="password" [formControlName]="f[0]" [placeholder]="f[1] + ' *'" autocomplete="new-password" /></app-password-toggle>
        } @else {
          <input [formControlName]="f[0]" [placeholder]="f[1] + ' *'" />
        }
        @if (problem(form.controls[f[0]], f[1]); as message) { <small class="error">{{ message }}</small> }
      }
      @if (form.controls['confirm_password'].value && form.hasError('passwordMismatch')) { <small class="error">Passwords do not match.</small> }
      <button [disabled]="form.invalid">Add organization</button>
      <button type="button" class="ghost" (click)="d.close()">Cancel</button>
    </form>
    </dialog>
    @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
    <app-list-bar [sorts]="['name', 'created_at']" filterKey="status" [filterOptions]="['active', 'inactive']"
      [total]="total()" (changed)="query = $event; load()" />
    <table>
      @for (t of tenants(); track t.id) {
        <tr>
          <td>{{ t.name }}</td><td>{{ t.code }}</td><td><app-status-badge [status]="t.status" /></td>
          <td><app-reset-password [tenantId]="t.id" [name]="t.name" /></td>
          <td><button (click)="toggle(t)">{{ t.status === 'active' ? 'Deactivate' : 'Activate' }}</button></td>
        </tr>
      } @empty { <tr><td><app-empty-state message="No organizations match." /></td></tr> }
    </table>
  `,
})
export class Tenants {
  private api = inject(TenantService);
  query: Query = {};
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
  tenants = signal<Tenant[]>([]);
  error = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  load() {
    this.api.list(this.query).subscribe({ next: (r) => { this.tenants.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  create() {
    this.error.set('');
    const { confirm_password, ...body } = this.form.getRawValue();
    this.api.create(Object.fromEntries(Object.entries(body).map(([k, v]) => [k, k === 'org_admin_password' ? v : v.trim()]))).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  toggle(t: Tenant) {
    this.api.setActive(t.id, t.status !== 'active')
      .subscribe({ next: () => this.load(), error: this.fail });
  }
}
