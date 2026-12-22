import { ChangeDetectionStrategy } from '@angular/core';
import { AutofocusDirective } from '../../shared/directives';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { Router } from '@angular/router';
import { homeFor } from '../../core/auth.models';
import { AuthStore } from '../../core/auth.store';
import { errorMessage } from '../../core/error-message';

@Component({
  selector: 'app-login',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [AutofocusDirective, ReactiveFormsModule],
  template: `
    <main class="login">
      <form class="panel" [formGroup]="form" (ngSubmit)="submit()">
        <h1>ProjectSphere</h1>
        <label>Email <input appAutofocus type="email" formControlName="email" autocomplete="username" /></label>
        @if (form.controls.email.touched && form.controls.email.invalid) {
          <small class="error">Enter a valid email address.</small>
        }
        <label>Password <input type="password" formControlName="password" autocomplete="current-password" /></label>
        @if (form.controls.password.touched && form.controls.password.invalid) {
          <small class="error">Enter your password.</small>
        }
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
    email: ['', [Validators.required, Validators.email]],
    password: ['', Validators.required],
  });
  loading = signal(false);
  error = signal('');

  submit() {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    this.loading.set(true);
    this.error.set('');
    const { email, password } = this.form.getRawValue();
    this.auth.login(email, password).subscribe({
      next: (user) => this.router.navigateByUrl(homeFor(user.role)),
      error: (err: HttpErrorResponse) => {
        this.error.set(errorMessage(err));
        this.loading.set(false);
      },
    });
  }
}
