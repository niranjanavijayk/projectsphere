// TEST: checks validation

import { FormControl, FormGroup } from '@angular/forms';
import { recentEmails, rememberEmail } from '../core/recent-emails';
import { datesInOrder, email, newPassword, notPast, personName, problem, today } from './validation';

const ok = (rule: typeof email, value: string) => rule(new FormControl(value)) === null;

describe('field rules', () => {
  it('checks emails, names and new passwords', () => {
    expect(ok(email, 'a@acme.test')).toBe(true);
    expect(ok(email, 'a@acme')).toBe(false);
    expect(ok(personName, "Anne O'Neil")).toBe(true);
    expect(ok(personName, '1234')).toBe(false);
    expect(ok(newPassword, 'Passw0rd!')).toBe(true);
    expect(ok(newPassword, 'password1')).toBe(false);
    expect(ok(newPassword, 'password')).toBe(false);
  });

  it('checks dates', () => {
    expect(ok(notPast, today())).toBe(true);
    expect(ok(notPast, '2000-01-01')).toBe(false);
    const form = new FormGroup({ start: new FormControl('2026-02-02'), end: new FormControl('2026-02-01') });
    expect(datesInOrder('start', 'end')(form)).toEqual({ dateOrder: true });
  });

  it('warns only after the field is left', () => {
    const control = new FormControl('a@', email);
    expect(problem(control, 'Email')).toBe('');
    control.markAsTouched();
    expect(problem(control, 'Email')).toContain('valid email');
  });

  it('remembers each signed-in email once, newest first', () => {
    localStorage.clear();
    rememberEmail('A@x.test');
    rememberEmail('b@x.test');
    rememberEmail('a@x.test');
    expect(recentEmails()).toEqual(['a@x.test', 'b@x.test']);
  });
});
