import { ChangeDetectionStrategy } from '@angular/core';
import { EmptyState, StatusBadge } from '../../shared/ui';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Query, Tenant, TenantService } from '../../core/services/api.services';
import { ListBar } from '../../shared/list-bar';

const FIELDS = [
  ['name', 'Organization name'], ['code', 'Short code'], ['contact_email', 'Contact email'],
  ['org_admin_name', 'Admin name'], ['org_admin_email', 'Admin email'], ['org_admin_password', 'Admin password (8+)'],
];

@Component({
  selector: 'app-tenants',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [EmptyState, StatusBadge, ReactiveFormsModule, ListBar],
  template: `
    <h1>Organizations</h1>
    <button class="new" (click)="d.showModal()">+ Add organization</button>
    <dialog #d aria-label="Add organization">
    <h2>Add organization</h2>
    <form class="row" [formGroup]="form" (ngSubmit)="create(); d.close()">
      @for (f of fields; track f[0]) {
        <input [formControlName]="f[0]" [placeholder]="f[1]" [type]="f[0].endsWith('password') ? 'password' : 'text'" />
      }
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
  form = new FormGroup(
    Object.fromEntries(FIELDS.map(([key]) => [key, new FormControl('', { nonNullable: true, validators: Validators.required })])),
  );
  tenants = signal<Tenant[]>([]);
  error = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  load() {
    this.api.list(this.query).subscribe({ next: (r) => { this.tenants.set(r.data); this.total.set(r.total); }, error: this.fail });
  }
  create() {
    this.error.set('');
    this.api.create(this.form.getRawValue()).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  toggle(t: Tenant) {
    this.api.setActive(t.id, t.status !== 'active')
      .subscribe({ next: () => this.load(), error: this.fail });
  }
}
