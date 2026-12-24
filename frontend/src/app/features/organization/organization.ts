// Imports
import { DataService } from '../../core/services/data.service';
import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Card } from '../../shared/ui';
import { email, personName, problem, title } from '../../shared/validation';

// Component settings: tag, imports and HTML
@Component({
  selector: 'app-organization',                      // Tag name of this component
  imports: [ReactiveFormsModule, Card],              // Things the template uses
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  template: `
    <!-- Heading -->
    <h1>Company profile</h1>
    <!-- Uses the card component -->
    <app-card heading="Organization details">
      <!-- Form: (ngSubmit) runs when submitted -->
      <form [formGroup]="form" (ngSubmit)="save()">
        <!-- Label -->
        <label>Name * <input formControlName="name" /></label>
        @if (problem(form.controls.name, 'Name'); as message) { <small class="error">{{ message }}</small> }
        <!-- Label -->
        <label>Contact person <input formControlName="contact_name" /></label>
        @if (problem(form.controls.contact_name, 'Contact person'); as message) { <small class="error">{{ message }}</small> }
        <!-- Label -->
        <label>Contact email * <input formControlName="contact_email" type="email" /></label>
        @if (problem(form.controls.contact_email, 'Contact email'); as message) { <small class="error">{{ message }}</small> }
        <!-- Show the error message, if any -->
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        @if (saved()) { <p role="status">Saved.</p> }
        <!-- Button; (click) runs a function -->
        <button [disabled]="form.invalid">Save changes</button>
      </form>
    </app-card>
    <!-- Uses the card component -->
    <app-card heading="Support access">
      <!-- Line of text -->
      <p>Allow a Super Admin to view a read-only summary of this organization temporarily.</p>
      <!-- Show only if true -->
      @if (supportActive()) {
        <!-- Line of text -->
        <p role="status">Active until {{ supportExpires() }}.</p>
      <!-- Otherwise -->
      } @else {
        <!-- Line of text -->
        <p>No active support access.</p>
      }
      <!-- Label -->
      <label>Reason <input [value]="supportReason()" (input)="supportReason.set($any($event.target).value)" /></label>
      <!-- Label -->
      <label>Duration (minutes) <input type="number" min="1" max="1440" [value]="supportMinutes()" (input)="supportMinutes.set(+$any($event.target).value)" /></label>
      <!-- Button; (click) runs a function -->
      <button type="button" (click)="grantSupport()">Grant temporary access</button>
      @if (supportActive()) { <button type="button" class="ghost" (click)="revokeSupport()">Revoke access</button> }
    </app-card>
  `,
})

// The organization class
export class Organization implements OnInit {
  // Get a shared service (dependency injection)
  private data = inject(DataService);

  // Form: read from a shared service
  form = inject(FormBuilder).nonNullable.group({
    name: ['', [Validators.required, title, Validators.maxLength(150)]],   // Input name with its rules
    contact_name: ['', personName],
    contact_email: ['', [Validators.required, email]],   // Input contact email with its rules
  });
  // Screen value: the view updates when it changes
  error = signal('');
  // Screen value: the view updates when it changes
  saved = signal(false);
  // Screen value: the view updates when it changes
  supportActive = signal(false);
  // Screen value: the view updates when it changes
  supportExpires = signal('');
  // Screen value: the view updates when it changes
  supportReason = signal('Platform support request');
  // Screen value: the view updates when it changes
  supportMinutes = signal(30);
  problem = problem;
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  // Runs when the screen opens
  ngOnInit() {
    // Call the API; subscribe starts the request
    this.data.organization().subscribe({ next: (o) => this.form.patchValue(o), error: this.fail });

    // Run load support access
    this.loadSupportAccess();
  }

  // Load support access
  loadSupportAccess() {
    // Call the API; subscribe starts the request
    this.data.supportAccessStatus().subscribe({
      // When it succeeds
      next: (s) => { this.supportActive.set(s.active); this.supportExpires.set(s.expires_at ?? ''); },
      error: this.fail,   // When it fails
    });
  }

  // Grant support
  grantSupport() {
    // Clear the old error
    this.error.set('');
    // Call the API; subscribe starts the request
    this.data.grantSupportAccess(this.supportMinutes(), this.supportReason()).subscribe({
      next: () => this.loadSupportAccess(), error: this.fail,   // When it succeeds
    });
  }

  // Revoke support
  revokeSupport() {
    // Clear the old error
    this.error.set('');
    // Call the API; subscribe starts the request
    this.data.revokeSupportAccess().subscribe({ next: () => this.loadSupportAccess(), error: this.fail });
  }
  // Save the edited values
  save() {
    // Clear the old error
    this.error.set('');

    // Update saved on screen
    this.saved.set(false);
    // Call the API; subscribe starts the request
    this.data.saveOrganization(this.form.getRawValue()).subscribe({ next: () => this.saved.set(true), error: this.fail });
  }
}
