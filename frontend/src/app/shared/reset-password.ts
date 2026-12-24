// Imports
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, inject, input, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { errorMessage } from '../core/error-message';

export const STRONG = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^A-Za-z0-9]).{8,72}$/;

/** Give userId (Org Admin screen) or tenantId (Super Admin screen). */
// Component settings: tag, imports and HTML
@Component({
  selector: 'app-reset-password',                    // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [ReactiveFormsModule],                    // Things the template uses
  template: `
    <!-- Button; (click) runs a function -->
    <button type="button" class="ghost" (click)="open(); d.showModal()">Reset password</button>
    <!-- Popup window -->
    <dialog #d aria-label="Reset password">
      <!-- Heading -->
      <h2>Reset password for {{ name() }}</h2>
      <!-- Form: (ngSubmit) runs when submitted -->
      <form class="row" [formGroup]="form" (ngSubmit)="save()">
        @if (tenantId()) { <input formControlName="email" type="email" placeholder="Organization Admin email *" /> }
        <!-- Input box -->
        <input formControlName="password" [type]="show() ? 'text' : 'password'" placeholder="Temporary password *" autocomplete="new-password" />
        <!-- Input box -->
        <input formControlName="confirm" [type]="show() ? 'text' : 'password'" placeholder="Confirm password *" autocomplete="new-password" />
        <!-- Label -->
        <label><input type="checkbox" (change)="show.set(!show())" /> Show password</label>
        <!-- Small note -->
        <small>8 or more characters with upper and lower case, a number and a symbol.</small>
        @if (message()) { <p role="status" [class.error]="failed()">{{ message() }}</p> }
        <!-- Button; (click) runs a function -->
        <button [disabled]="busy()">Save password</button>
        <!-- Button; (click) runs a function -->
        <button type="button" class="ghost" (click)="d.close()">Close</button>
      </form>
    </dialog>
  `,
})

// The reset password class
export class ResetPassword {
  // Value received from the parent component
  name = input.required<string>();
  // Value received from the parent component
  userId = input<number>();
  // Value received from the parent component
  tenantId = input<number>();
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);

  // Form: read from a shared service
  form = inject(FormBuilder).nonNullable.group({
    email: ['', Validators.email],   // Input email with its rules
    password: '',
    confirm: '',
  });
  // Screen value: the view updates when it changes
  show = signal(false);
  // Screen value: the view updates when it changes
  busy = signal(false);
  // Screen value: the view updates when it changes
  failed = signal(false);
  // Screen value: the view updates when it changes
  message = signal('');

  // Open
  open() {
    // Empty the form
    this.form.reset();

    // Update message on screen
    this.message.set('');
  }

  // Problem
  problem(): string {
    // Read the form values
    const { email, password, confirm } = this.form.getRawValue();

    // Check the condition
    if (this.tenantId() && (!email || this.form.controls.email.invalid)) return 'Enter the admin email.';

    // Check the condition
    if (!STRONG.test(password)) return 'Password is not strong enough.';

    // Return the result
    return password === confirm ? '' : 'Passwords do not match.';
  }

  // Save the edited values
  save() {
    // Keep problem
    const problem = this.problem();

    // Update failed on screen
    this.failed.set(!!problem);

    // Update message on screen
    this.message.set(problem);

    // Check the condition
    if (problem) return;
    // Read the form values
    const { email, password } = this.form.getRawValue();

    // Keep url
    const url = this.tenantId() ? `/api/admin/tenants/${this.tenantId()}/admin-password` : `/api/users/${this.userId()}/password`;

    // Update busy on screen
    this.busy.set(true);
    this.http.post(url, { email, password }).subscribe({
      // When it succeeds
      next: () => {
        // Update busy on screen
        this.busy.set(false);
        // Empty the form
        this.form.reset();

        // Update message on screen
        this.message.set('Password reset. Share it with the user privately.');
      },

      // When it fails
      error: (e: HttpErrorResponse) => {
        // Update busy on screen
        this.busy.set(false);

        // Update failed on screen
        this.failed.set(true);

        // Update message on screen
        this.message.set(errorMessage(e));
      },
    });
  }
}
