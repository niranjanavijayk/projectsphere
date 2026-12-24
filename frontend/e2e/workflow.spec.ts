// TEST: checks workflow

import { expect, test } from '@playwright/test';

// Run against the Docker app with an Organization Admin's login in E2E_EMAIL and E2E_PASSWORD.
test('admin signs in and creates a project', async ({ page }) => {
  expect(process.env['E2E_EMAIL'], 'Set E2E_EMAIL first').toBeTruthy();
  expect(process.env['E2E_PASSWORD'], 'Set E2E_PASSWORD first').toBeTruthy();
  const name = `E2E ${Date.now()}`;
  await page.goto('/login');
  await page.locator('[formControlName=email]').fill(process.env['E2E_EMAIL']!);
  await page.locator('[formControlName=password]').fill(process.env['E2E_PASSWORD']!);
  await page.getByRole('button', { name: /sign in/i }).click();
  await expect(page, 'Sign-in did not reach the Organization Admin dashboard: check the email and password').toHaveURL(/\/dashboard$/);
  await page.getByRole('link', { name: 'Projects' }).first().click();
  await page.getByRole('button', { name: /new project/i }).click();
  const dialog = page.locator('dialog[open]');
  await dialog.locator('[formControlName=name]').fill(name);
  const manager = dialog.locator('[formControlName=manager]');
  await manager.selectOption({ index: 1 });
  await dialog.locator('button[type=submit], button:not([type])').first().click();
  await page.getByRole('searchbox', { name: 'Search' }).fill(name);
  await expect(page.getByText(name)).toBeVisible();
});
