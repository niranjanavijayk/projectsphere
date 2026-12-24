// TEST: checks settings

import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Settings } from './settings';

describe('platform settings', () => {
  it('loads the saved values and saves changes', () => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
    const page = TestBed.createComponent(Settings).componentInstance;
    const http = TestBed.inject(HttpTestingController);
    page.ngOnInit();
    http.expectOne('/api/admin/settings').flush({ support_email: 'help@x.io', allow_new_organizations: false });
    expect(page.form.getRawValue().support_email).toBe('help@x.io');
    page.save();
    const request = http.expectOne('/api/admin/settings');
    expect(request.request.method).toBe('PUT');
    request.flush({});
    expect(page.saved()).toBe(true);
    http.verify();
  });
});
