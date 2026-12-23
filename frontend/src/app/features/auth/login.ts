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

@Component({
  selector: 'app-login',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [AutofocusDirective, PasswordToggle, ReactiveFormsModule],
  template: `
    <main class="login">
      <form class="panel" [formGroup]="form" (ngSubmit)="submit()">
        <h1>ProjectSphere</h1>
        <label>Email <input appAutofocus type="email" formControlName="email" autocomplete="username" list="recent-emails" /></label>
        <datalist id="recent-emails">@for (e of recent; track e) { <option [value]="e"></option> }</datalist>
        @if (problem(form.controls.email, 'Email'); as message) { <small class="error">{{ message }}</small> }
        <label>Password <app-password-toggle><input type="password" formControlName="password" autocomplete="current-password" /></app-password-toggle></label>
        @if (problem(form.controls.password, 'Password'); as message) { <small class="error">{{ message }}</small> }
        @if (error()) {
          <p class="error" role="alert">{{ error() }}</p>
        }
        <button [disabled]="loading()">{{ loading() ? 'Signing in…' : 'Sign in' }}</button>
      </form>
    </main>
  `,
})
export class Login {
  private auth = inject(AuthStore);
  private router = inject(Router);

  form = inject(FormBuilder).nonNullable.group({
    email: ['', [Validators.required, email]],
    password: ['', Validators.required],
  });
  problem = problem;
  recent = recentEmails();
  loading = signal(false);
  error = signal('');

  submit() {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.error.set('');
    const { email: address, password } = this.form.getRawValue();
    this.auth.login(address.trim(), password).subscribe({
      next: (user) => {
        rememberEmail(address);
        this.router.navigateByUrl(homeFor(user.role));
      },
      error: (err: HttpErrorResponse) => {
        this.error.set(errorMessage(err));
        this.loading.set(false);
      },
    });
  }
}
