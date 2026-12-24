// Imports
import { ChangeDetectionStrategy } from '@angular/core';
import { AutofocusDirective } from '../../shared/directives';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { homeFor } from '../../core/auth.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';
import { recentEmails, rememberEmail } from '../../core/recent-emails';
import { email, problem } from '../../shared/validation';
import { PasswordToggle } from '../../shared/password';

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-login',                                                // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,                      // Redraw only when needed
  imports: [AutofocusDirective, PasswordToggle, ReactiveFormsModule],   // Things the template uses
  template: `
    <main class="login">
      <!-- Form: (ngSubmit) runs when submitted -->
      <form class="panel" [formGroup]="form" (ngSubmit)="submit()">
        <!-- Heading -->
        <h1>ProjectSphere</h1>
        <!-- Label -->
        <label>Email <input appAutofocus type="email" formControlName="email" autocomplete="username" list="recent-emails" /></label>
        <datalist id="recent-emails">@for (e of recent; track e) { <option [value]="e"></option> }</datalist>
        @if (problem(form.controls.email, 'Email'); as message) { <small class="error">{{ message }}</small> }
        <!-- Label -->
        <label>Password <app-password-toggle><input type="password" formControlName="password" autocomplete="current-password" /></app-password-toggle></label>
        @if (problem(form.controls.password, 'Password'); as message) { <small class="error">{{ message }}</small> }
        <!-- Show the error message, if any -->
        @if (error()) {
          <!-- Error message -->
          <p class="error" role="alert">{{ error() }}</p>
        }
        <!-- Button; (click) runs a function -->
        <button [disabled]="loading()">{{ loading() ? 'Signing in…' : 'Sign in' }}</button>
      </form>
    </main>
  `,
})

// The login class
export class Login {
  // Get a shared service (dependency injection)
  private auth = inject(AuthStore);
  // Get a shared service (dependency injection)
  private router = inject(Router);

  // Reactive form with validation
  form = inject(FormBuilder).nonNullable.group({
    email: ['', [Validators.required, email]],   // Input email with its rules
    password: ['', Validators.required],         // Input password with its rules
  });
  problem = problem;
  recent = recentEmails();
  // Screen value: the view updates when it changes
  loading = signal(false);
  // Screen value: the view updates when it changes
  error = signal('');

  // Runs when Sign in is clicked
  submit() {
    // Check the condition
    if (this.form.invalid) {
      this.form.markAllAsTouched();

      // Return the result
      return;
    }

    // Update loading on screen
    this.loading.set(true);
    // Clear the old error
    this.error.set('');
    // Read the form values
    const { email: address, password } = this.form.getRawValue();

    // Call the service: login
    this.auth.login(address.trim(), password).subscribe({
      // When it succeeds
      next: (user) => {
        rememberEmail(address);
        this.router.navigateByUrl(homeFor(user.role));
      },

      // When it fails
      error: (err: HttpErrorResponse) => {
        // Update error on screen
        this.error.set(errorMessage(err));

        // Update loading on screen
        this.loading.set(false);
      },
    });
  }
}
