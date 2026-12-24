// Imports
import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Card } from '../../shared/ui';
import { email, problem } from '../../shared/validation';

// Shape of a platform settings
interface PlatformSettings { support_email: string; allow_new_organizations: boolean; }

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-settings',                          // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  imports: [ReactiveFormsModule, Card],              // Things the template uses
  template: `
    <!-- Heading -->
    <h1>Platform settings</h1>
    <!-- Uses the card component -->
    <app-card heading="General">
      <!-- Form: (ngSubmit) runs when submitted -->
      <form [formGroup]="form" (ngSubmit)="save()">
        <!-- Label -->
        <label>Support email <input formControlName="support_email" type="email" /></label>
        @if (problem(form.controls.support_email, 'Support email'); as message) { <small class="error">{{ message }}</small> }
        <!-- Label -->
        <label><input type="checkbox" formControlName="allow_new_organizations" /> Allow new organizations to be registered</label>
        <!-- Show the error message, if any -->
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        @if (saved()) { <p role="status">Saved.</p> }
        <!-- Button; (click) runs a function -->
        <button [disabled]="form.invalid || !loaded()">Save settings</button>
      </form>
    </app-card>
  `,
})

// The settings class
export class Settings implements OnInit {
  // Get a shared service (dependency injection)
  private http = inject(HttpClient);

  // Form: read from a shared service
  form = inject(FormBuilder).nonNullable.group({ support_email: ['', email], allow_new_organizations: true });
  // Screen value: the view updates when it changes
  loaded = signal(false);
  // Screen value: the view updates when it changes
  saved = signal(false);
  // Screen value: the view updates when it changes
  error = signal('');
  problem = problem;
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  // Runs when the screen opens
  ngOnInit() {
    this.http.get<PlatformSettings>('/api/admin/settings')

      // Send the request and wait for the reply
      .subscribe({ next: (s) => { this.form.setValue(s); this.loaded.set(true); }, error: this.fail });
  }
  // Save the edited values
  save() {
    // Clear the old error
    this.error.set('');

    // Update saved on screen
    this.saved.set(false);
    this.http.put('/api/admin/settings', this.form.getRawValue())

      // Send the request and wait for the reply
      .subscribe({ next: () => this.saved.set(true), error: this.fail });
  }
}
