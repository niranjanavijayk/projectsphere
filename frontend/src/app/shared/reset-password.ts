import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { errorMessage } from '../core/error-message';

export const STRONG = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^A-Za-z0-9]).{8,72}$/;

/** Give userId (Org Admin screen) or tenantId (Super Admin screen). */
@Component({
  selector: 'app-reset-password',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  template: `
    <button type="button" class="ghost" (click)="open(); d.showModal()">Reset password</button>
    <dialog #d aria-label="Reset password">
      <h2>Reset password for {{ name() }}</h2>
      <form class="row" [formGroup]="form" (ngSubmit)="save()">
        @if (tenantId()) { <input formControlName="email" type="email" placeholder="Organization Admin email *" /> }
        <input formControlName="password" [type]="show() ? 'text' : 'password'" placeholder="Temporary password *" autocomplete="new-password" />
        <input formControlName="confirm" [type]="show() ? 'text' : 'password'" placeholder="Confirm password *" autocomplete="new-password" />
        <label><input type="checkbox" (change)="show.set(!show())" /> Show password</label>
        <small>8 or more characters with upper and lower case, a number and a symbol.</small>
        @if (message()) { <p role="status" [class.error]="failed()">{{ message() }}</p> }
        <button [disabled]="busy()">Save password</button>
        <button type="button" class="ghost" (click)="d.close()">Close</button>
      </form>
    </dialog>
  `,
})
export class ResetPassword {
  name = input.required<string>();
  userId = input<number>();
  tenantId = input<number>();
  private http = inject(HttpClient);
  form = inject(FormBuilder).nonNullable.group({
    email: ['', Validators.email],
    password: '',
    confirm: '',
  });
  show = signal(false);
  busy = signal(false);
  failed = signal(false);
  message = signal('');

  open() {
    this.form.reset();
    this.message.set('');
  }

  problem(): string {
    const { email, password, confirm } = this.form.getRawValue();
    if (this.tenantId() && (!email || this.form.controls.email.invalid)) return 'Enter the admin email.';
    if (!STRONG.test(password)) return 'Password is not strong enough.';
    return password === confirm ? '' : 'Passwords do not match.';
  }

  save() {
    const problem = this.problem();
    this.failed.set(!!problem);
    this.message.set(problem);
    if (problem) return;
    const { email, password } = this.form.getRawValue();
    const url = this.tenantId() ? `/api/admin/tenants/${this.tenantId()}/admin-password` : `/api/users/${this.userId()}/password`;
    this.busy.set(true);
    this.http.post(url, { email, password }).subscribe({
      next: () => {
        this.busy.set(false);
        this.form.reset();
        this.message.set('Password reset. Share it with the user privately.');
      },
      error: (e: HttpErrorResponse) => {
        this.busy.set(false);
        this.failed.set(true);
        this.message.set(errorMessage(e));
      },
    });
  }
}
