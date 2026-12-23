import { HttpClient, HttpErrorResponse } from '@angular/common/http';
import { ChangeDetectionStrategy, Component, OnInit, inject, signal } from '@angular/core';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { errorMessage } from '../../core/error-message';
import { Card } from '../../shared/ui';
import { email, problem } from '../../shared/validation';

interface PlatformSettings { support_email: string; allow_new_organizations: boolean; }

@Component({
  selector: 'app-settings',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule, Card],
  template: `
    <h1>Platform settings</h1>
    <app-card heading="General">
      <form [formGroup]="form" (ngSubmit)="save()">
        <label>Support email <input formControlName="support_email" type="email" /></label>
        @if (problem(form.controls.support_email, 'Support email'); as message) { <small class="error">{{ message }}</small> }
        <label><input type="checkbox" formControlName="allow_new_organizations" /> Allow new organizations to be registered</label>
        @if (error()) { <p class="error" role="alert">{{ error() }}</p> }
        @if (saved()) { <p role="status">Saved.</p> }
        <button [disabled]="form.invalid || !loaded()">Save settings</button>
      </form>
    </app-card>
  `,
})
export class Settings implements OnInit {
  private http = inject(HttpClient);
  form = inject(FormBuilder).nonNullable.group({ support_email: ['', email], allow_new_organizations: true });
  loaded = signal(false);
  saved = signal(false);
  error = signal('');
  problem = problem;
  private fail = (e: HttpErrorResponse) => this.error.set(errorMessage(e));

  ngOnInit() {
    this.http.get<PlatformSettings>('/api/admin/settings')
      .subscribe({ next: (s) => { this.form.setValue(s); this.loaded.set(true); }, error: this.fail });
  }
  save() {
    this.error.set('');
    this.saved.set(false);
    this.http.put('/api/admin/settings', this.form.getRawValue())
      .subscribe({ next: () => this.saved.set(true), error: this.fail });
  }
}
