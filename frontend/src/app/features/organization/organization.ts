import { DataService } from '../../core/services/data.service';
import { HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Card } from '../../shared/ui';
import { email, personName, problem, title } from '../../shared/validation';

@Component({
  selector: 'app-organization',
  imports: [ReactiveFormsModule, Card],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <h1>Company profile</h1>
    <app-card heading="Organization details">
      <form [formGroup]="form" (ngSubmit)="save()">
        <label>Name * <input formControlName="name" /></label>
        @if (problem(form.controls.name, 'Name'); as message) { <small class="error">{{ message }}</small> }
        <label>Contact person <input formControlName="contact_name" /></label>
        @if (problem(form.controls.contact_name, 'Contact person'); as message) { <small class="error">{{ message }}</small> }
        <label>Contact email * <input formControlName="contact_email" type="email" /></label>
        @if (problem(form.controls.contact_email, 'Contact email'); as message) { <small class="error">{{ message }}</small> }
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        @if (saved()) { <p role="status">Saved.</p> }
        <button [disabled]="form.invalid">Save changes</button>
      </form>
    </app-card>
    <app-card heading="Support access">
      <p>Allow a Super Admin to view a read-only summary of this organization temporarily.</p>
      @if (supportActive()) {
        <p role="status">Active until {{ supportExpires() }}.</p>
      } @else {
        <p>No active support access.</p>
      }
      <label>Reason <input [value]="supportReason()" (input)="supportReason.set($any($event.target).value)" /></label>
      <label>Duration (minutes) <input type="number" min="1" max="1440" [value]="supportMinutes()" (input)="supportMinutes.set(+$any($event.target).value)" /></label>
      <button type="button" (click)="grantSupport()">Grant temporary access</button>
      @if (supportActive()) { <button type="button" class="ghost" (click)="revokeSupport()">Revoke access</button> }
    </app-card>
  `,
})
export class Organization implements OnInit {
  private data = inject(DataService);
  form = inject(FormBuilder).nonNullable.group({
    name: ['', [Validators.required, title, Validators.maxLength(150)]],
    contact_name: ['', personName],
    contact_email: ['', [Validators.required, email]],
  });
  error = signal('');
  saved = signal(false);
  supportActive = signal(false);
  supportExpires = signal('');
  supportReason = signal('Platform support request');
  supportMinutes = signal(30);
  problem = problem;
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  ngOnInit() {
    this.data.organization().subscribe({ next: (o) => this.form.patchValue(o), error: this.fail });
    this.loadSupportAccess();
  }
  loadSupportAccess() {
    this.data.supportAccessStatus().subscribe({
      next: (s) => { this.supportActive.set(s.active); this.supportExpires.set(s.expires_at ?? ''); },
      error: this.fail,
    });
  }
  grantSupport() {
    this.error.set('');
    this.data.grantSupportAccess(this.supportMinutes(), this.supportReason()).subscribe({
      next: () => this.loadSupportAccess(), error: this.fail,
    });
  }
  revokeSupport() {
    this.error.set('');
    this.data.revokeSupportAccess().subscribe({ next: () => this.loadSupportAccess(), error: this.fail });
  }
  save() {
    this.error.set('');
    this.saved.set(false);
    this.data.saveOrganization(this.form.getRawValue()).subscribe({ next: () => this.saved.set(true), error: this.fail });
  }
}
