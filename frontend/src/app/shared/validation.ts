// Imports
import { AbstractControl, ValidationErrors, ValidatorFn } from '@angular/forms';

// Helper to build custom validators
const rule = (ok: (value: string) => boolean, message: string): ValidatorFn =>
  (control: AbstractControl): ValidationErrors | null => {
    // Keep value
    const value = String(control.value ?? '').trim();
    // Empty values are left to `required`, so optional fields stay optional.
    return !value || ok(value) ? null : { rule: message };
  };

export const notBlank: ValidatorFn = (control) => (String(control.value ?? '').trim() ? null : { required: true });

export const email = rule(
  (v) => v.length <= 254 && /^[^\s@]+@[^\s@.]+(\.[^\s@.]+)+$/.test(v),
  'Enter a valid email, like name@company.com.',
);
export const personName = rule(
  (v) => v.length >= 2 && v.length <= 150 && /^[\p{L}\p{M} .'-]+$/u.test(v) && /\p{L}/u.test(v),
  'Use at least 2 letters. Numbers and symbols are not allowed.',
);
export const title = rule((v) => v.length >= 2 && /[\p{L}\p{N}]/u.test(v), 'Use at least 2 characters, including a letter or number.');
export const orgCode = rule((v) => /^[A-Za-z0-9_-]{2,50}$/.test(v), 'Use 2 or more letters, numbers, - or _ with no spaces.');
export const newPassword = rule(
  (v) => v.length >= 8 && v.length <= 72 && /\p{Lu}/u.test(v) && /\p{Ll}/u.test(v) && /\d/.test(v) && /[^\p{L}\p{N}]/u.test(v),
  'Use 8 to 72 characters with upper and lower case, a number and a symbol.',
);

/** Today as YYYY-MM-DD in the user's own time zone. */
export const today = () => new Date().toLocaleDateString('en-CA');
export const notPast = rule((v) => v >= today(), 'The date cannot be in the past.');

export const datesInOrder =
  (start: string, end: string): ValidatorFn =>
  (form) => {
    // Keep from
    const from = form.get(start)?.value;

    // Keep to
    const to = form.get(end)?.value;

    // Return the result
    return from && to && to < from ? { dateOrder: true } : null;
  };

/** Message to show under a field, only after the user has left it. */
export function problem(control: AbstractControl, label: string): string {
  // Check the condition
  if (!control.touched || !control.errors) return '';

  // Return the result
  return control.errors['required'] ? `${label} is required.` : (control.errors['rule'] ?? '');
}
