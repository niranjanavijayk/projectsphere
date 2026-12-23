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
  problem = problem;
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  ngOnInit() {
    this.data.organization().subscribe({ next: (o) => this.form.patchValue(o), error: this.fail });
  }
  save() {
    this.error.set('');
    this.saved.set(false);
    this.data.saveOrganization(this.form.getRawValue()).subscribe({ next: () => this.saved.set(true), error: this.fail });
  }
}
