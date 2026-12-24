// TEST: checks password rules

import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Tenants } from '../features/tenants/tenants';
import { Users } from '../features/users/users';
import { PasswordToggle } from './password';

describe('passwords', () => {
  beforeEach(() => TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] }));

  it('eye button shows and hides the password', () => {
    const fixture = TestBed.createComponent(PasswordToggle);
    const host: HTMLElement = fixture.nativeElement;
    const input = document.createElement('input');
    input.type = 'password';
    host.prepend(input);
    fixture.componentInstance.toggle();
    expect(input.type).toBe('text');
    fixture.componentInstance.toggle();
    expect(input.type).toBe('password');
  });

  it('add person needs matching passwords and does not send the confirmation', () => {
    const page = TestBed.createComponent(Users).componentInstance;
    page.form.patchValue({ name: 'Asha', email: 'a@x.test', password: 'Passw0rd!1', confirm_password: 'Passw0rd!2' });
    expect(page.form.invalid).toBe(true);
    page.form.patchValue({ confirm_password: 'Passw0rd!1' });
    expect(page.form.valid).toBe(true);
    page.create();
    const req = TestBed.inject(HttpTestingController).expectOne('/api/users');
    expect(req.request.body).not.toHaveProperty('confirm_password');
  });

  it('add organization needs matching passwords and does not send the confirmation', () => {
    const page = TestBed.createComponent(Tenants).componentInstance;
    page.form.setValue({
      name: 'Acme', code: 'AC1', contact_email: 'c@acme.test', org_admin_name: 'Asha',
      org_admin_email: 'a@acme.test', org_admin_password: 'Passw0rd!1', confirm_password: 'Passw0rd!1',
    });
    page.form.controls['confirm_password'].setValue('Passw0rd!2');
    expect(page.form.invalid).toBe(true);
    page.form.controls['confirm_password'].setValue('Passw0rd!1');
    expect(page.form.valid).toBe(true);
    page.create();
    const req = TestBed.inject(HttpTestingController).expectOne('/api/admin/tenants');
    expect(req.request.body).not.toHaveProperty('confirm_password');
  });
});
