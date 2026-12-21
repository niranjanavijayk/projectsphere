import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { Page } from '../../core/api.models';
import { errorMessage } from '../../core/error-message';

interface Tenant { id: number; name: string; code: string; status: string; }

const FIELDS = [
  ['name', 'Organization name'], ['code', 'Short code'], ['contact_email', 'Contact email'],
  ['org_admin_name', 'Admin name'], ['org_admin_email', 'Admin email'], ['org_admin_password', 'Admin password (8+)'],
];

@Component({
  selector: 'app-tenants',
  imports: [ReactiveFormsModule],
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
    <table>
      @for (t of tenants(); track t.id) {
        <tr>
          <td>{{ t.name }}</td><td>{{ t.code }}</td><td>{{ t.status }}</td>
          <td><button (click)="toggle(t)">{{ t.status === 'active' ? 'Deactivate' : 'Activate' }}</button></td>
        </tr>
      } @empty { <tr><td>No organizations yet.</td></tr> }
    </table>
  `,
})
export class Tenants {
  private http = inject(HttpClient);
  fields = FIELDS;
  form = new FormGroup(
    Object.fromEntries(FIELDS.map(([key]) => [key, new FormControl('', { nonNullable: true, validators: Validators.required })])),
  );
  tenants = signal<Tenant[]>([]);
  error = signal('');
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  constructor() { this.load(); }
  load() {
    this.http.get<Page<Tenant>>('/api/admin/tenants?page_size=100').subscribe({ next: (r) => this.tenants.set(r.data), error: this.fail });
  }
  create() {
    this.error.set('');
    this.http.post('/api/admin/tenants', this.form.getRawValue()).subscribe({ next: () => { this.form.reset(); this.load(); }, error: this.fail });
  }
  toggle(t: Tenant) {
    this.http.patch(`/api/admin/tenants/${t.id}/status`, { active: t.status !== 'active' })
      .subscribe({ next: () => this.load(), error: this.fail });
  }
}
