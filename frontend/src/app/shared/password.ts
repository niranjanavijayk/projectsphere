// Imports
import { ChangeDetectionStrategy, Component, ElementRef, inject, signal } from '@angular/core';
import { AbstractControl, ValidatorFn } from '@angular/forms';

/** Wraps a password input and adds a show/hide eye button. */
// Component settings: tag, imports and HTML
@Component({
  selector: 'app-password-toggle',                   // Tag name of this component
  changeDetection: ChangeDetectionStrategy.OnPush,   // Redraw only when needed
  template: `
    <ng-content />
    <!-- Button; (click) runs a function -->
    <button type="button" class="ghost eye" (click)="toggle()" [attr.aria-label]="shown() ? 'Hide password' : 'Show password'" [attr.aria-pressed]="shown()">
      <svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true">
        <!-- Line of text -->
        <path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" />
        @if (shown()) { <path d="M4 4l16 16" /> }
      </svg>
    </button>
  `,
  styles: `
    :host { display: block; position: relative; width: 100%; }
    :host ::ng-deep input { width: 100%; padding-right: 48px; }
    .eye.ghost { position: absolute; right: 4px; bottom: 0; top: 0; margin: auto 0; height: 34px; padding: 0 9px; color: inherit; background: transparent; border: 0; }
    .eye.ghost:hover:not(:disabled) { transform: none; }
  `,
})

// The password toggle class
export class PasswordToggle {
  private host = inject<ElementRef<HTMLElement>>(ElementRef);
  // Screen value: the view updates when it changes
  shown = signal(false);

  // Switch on or off
  toggle() {
    this.shown.update((v) => !v);
    this.host.nativeElement.querySelector('input')!.type = this.shown() ? 'text' : 'password';
  }
}

/** Form-level check that the two named password fields are equal. */
export const passwordsMatch =
  (password: string, confirm: string): ValidatorFn =>
  (form: AbstractControl) =>
    form.get(password)?.value === form.get(confirm)?.value ? null : { passwordMismatch: true };
