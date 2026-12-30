import type { Page } from '@playwright/test';

import { expect, test } from '../../fixtures/test.ts';
import { readE2eEnv } from '../../lib/env.ts';
import { appPath } from '../../lib/paths.ts';
import {
  fillRegisterStep1,
  fillRegisterStep2,
  fillRegisterSteps,
  type RegisterData,
} from '../../lib/register.ts';

const REQUIRED = [/Privacy policy/, /processing of my personal data/, /Terms of use/];

function uniqueEmail(): string {
  return `reg-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 5)}@corelog.test`;
}

const IDENTITY = {
  firstName: 'Ana  Maria',
  lastName: "Torres O'Brien",
  phone: '+51 912 345 678',
};

function account(email: string, password: string): RegisterData {
  return { ...IDENTITY, email, password };
}

/** Accounts have no hard delete: the account the test created is deactivated through the API. */
async function removeAccount(page: Page, password: string): Promise<void> {
  const token = await page.evaluate(() => window.localStorage.getItem('corelog.auth.token'));
  if (!token) return;
  await page.request.post(`${readE2eEnv().apiURL}/users/me/deactivate`, {
    headers: { Authorization: `Bearer ${token}` },
    data: { password },
  });
}

test.describe('account registration (/register)', () => {
  test('the password and its confirmation must match and submitting waits for the consents', async ({
    page,
  }) => {
    await page.goto(appPath('/register'));
    await expect(page.getByRole('heading', { name: 'Create account' })).toBeVisible();
    const data = account(uniqueEmail(), 'Secretive-12345');
    await fillRegisterStep1(page, data);
    await page.getByTestId('register-next').click();
    await fillRegisterStep2(page, { ...data, confirmation: 'Secretive-1234' });
    await expect(page.getByText('The passwords do not match')).toBeVisible();

    // Fixing the first field re-evaluates the confirmation; changing it again breaks it again.
    await page.getByLabel(/^Password/).fill('Secretive-1234');
    await expect(page.getByText('The passwords do not match')).toBeHidden();
    await page.getByLabel(/^Password/).fill('Secretive-12345');
    await expect(page.getByText('The passwords do not match')).toBeVisible();
    await page.getByLabel(/^Confirm password/).fill('Secretive-12345');
    await expect(page.getByText('The passwords do not match')).toBeHidden();

    // The last step is reached only with a valid account step.
    await page.getByTestId('register-next').click();
    await expect(page.getByTestId('register-step-3')).toBeVisible();
    const submit = page.getByRole('button', { name: 'Create account' });
    // Valid data alone is not enough: the three documents must be accepted.
    await expect(submit).toBeDisabled();
    await page.getByRole('checkbox', { name: REQUIRED[0] }).check();
    await page.getByRole('checkbox', { name: REQUIRED[1] }).check();
    await expect(submit).toBeDisabled();
    await page.getByRole('checkbox', { name: REQUIRED[2] }).check();
    await expect(submit).toBeEnabled();
    await expect(page.getByRole('checkbox', { name: /communications/ })).not.toBeChecked();
  });

  test('names and phone show their rules', async ({ page }) => {
    await page.goto(appPath('/register'));
    await page.getByLabel(/^First name/).fill('Ana1');
    await page.getByLabel(/^Last name/).fill('  ');
    await page.getByLabel(/^Phone/).fill('12');
    await page.getByTestId('register-next').click();
    await expect(page.getByTestId('register-step-1')).toBeVisible();
    await expect(page.getByText('Use only letters, spaces, hyphens and apostrophes')).toBeVisible();
    await expect(page.getByText('Enter your last name')).toBeVisible();
    await expect(
      page.getByText('The phone number is not valid for the chosen country'),
    ).toBeVisible();
  });

  test('a pasted international number changes the country and is formatted while typing', async ({
    page,
  }) => {
    await page.goto(appPath('/register'));
    const phone = page.getByLabel(/^Phone/);
    await phone.fill('+57 321 123 4567');
    await expect(page.getByRole('button', { name: /Country: Colombia/ })).toBeVisible();
    await expect(phone).toHaveValue('321 123 4567');

    await page.getByRole('button', { name: /Country:/ }).click();
    await page.getByRole('combobox', { name: /Search country/ }).fill('peru');
    await page.getByRole('option', { name: /Peru/ }).click();
    await expect(page.getByRole('button', { name: /Country: Peru/ })).toBeVisible();
    await expect(phone).toBeFocused();
  });

  test('each document is read in a window and accepting it there ticks its box', async ({
    page,
  }) => {
    await page.goto(appPath('/register'));
    await fillRegisterSteps(page, account(uniqueEmail(), 'Secretive-12345'));
    const box = page.getByRole('checkbox', { name: REQUIRED[0] });
    await expect(box).not.toBeChecked();

    await page.getByRole('button', { name: 'Privacy policy', exact: true }).first().click();
    const dialog = page.getByRole('dialog', { name: 'Política de privacidad' });
    await expect(dialog).toBeVisible();
    await expect(dialog.getByText(/Version \d+/)).toBeVisible();
    await expect(dialog.getByText(/Borrador de plantilla/)).toBeVisible();

    // Escape closes without ticking and returns focus to the link.
    await page.keyboard.press('Escape');
    await expect(dialog).toBeHidden();
    await expect(box).not.toBeChecked();
    await expect(
      page.getByRole('button', { name: 'Privacy policy', exact: true }).first(),
    ).toBeFocused();

    await page.getByRole('button', { name: 'Privacy policy', exact: true }).first().click();
    await page.getByRole('button', { name: 'Accept and close' }).click();
    await expect(dialog).toBeHidden();
    await expect(box).toBeChecked();
  });

  test('the footer links open the document without ticking anything', async ({ page }) => {
    await page.goto(appPath('/register'));
    const footer = page.getByRole('navigation', { name: 'Legal documents' });
    for (const [link, title] of [
      ['Privacy', 'Política de privacidad'],
      ['Personal data', 'Política de tratamiento de datos personales'],
      ['Terms', 'Términos de uso'],
      ['Cookies', 'Política de cookies'],
    ] as const) {
      await footer.getByRole('button', { name: link }).click();
      const dialog = page.getByRole('dialog', { name: title });
      await expect(dialog).toBeVisible();
      await expect(dialog.getByRole('button', { name: 'Accept and close' })).toHaveCount(0);
      await dialog.getByRole('button', { name: 'Close', exact: true }).last().click();
      await expect(dialog).toBeHidden();
    }
    await expect(page.getByRole('checkbox', { checked: true })).toHaveCount(0);
  });

  test('creates the account with names, phone and consents and reaches /onboarding', async ({
    browser,
  }) => {
    const { password } = readE2eEnv();
    test.skip(!password, 'E2E_USER_PASSWORD is not set');
    const context = await browser.newContext();
    const page = await context.newPage();
    const email = uniqueEmail();
    try {
      await page.goto(appPath('/register'));
      await fillRegisterSteps(page, account(email, password ?? ''));
      for (const name of REQUIRED) await page.getByRole('checkbox', { name }).check();
      await page.getByRole('checkbox', { name: /communications/ }).check();
      await page.getByRole('button', { name: 'Create account' }).click();
      await expect(page).toHaveURL(/\/onboarding/);

      const token = await page.evaluate(() => window.localStorage.getItem('corelog.auth.token'));
      const headers = { Authorization: `Bearer ${token}` };
      const me = await page.request.get(`${readE2eEnv().apiURL}/users/me`, { headers });
      const { data: user } = (await me.json()) as {
        data: {
          first_name: string;
          last_name: string;
          phone: { country: string; number: string; verified: boolean };
          pending_consents: unknown[];
        };
      };
      // Names are trimmed and their inner spaces collapsed before they are sent.
      expect(user.first_name).toBe('Ana Maria');
      expect(user.last_name).toBe("Torres O'Brien");
      expect(user.phone).toMatchObject({ country: 'PE', number: '912345678', verified: false });
      expect(user.pending_consents).toEqual([]);

      const consents = await page.request.get(`${readE2eEnv().apiURL}/me/consents`, { headers });
      const { data: status } = (await consents.json()) as {
        data: { accepted: Array<{ slug: string }> };
      };
      expect(status.accepted.map((c) => c.slug).sort()).toEqual([
        'communications',
        'data_processing',
        'privacy_policy',
        'terms_of_use',
      ]);
    } finally {
      await removeAccount(page, password ?? '');
      await context.close();
    }
  });

  test('a repeated email is explained next to the field', async ({ browser, data }) => {
    const { password } = readE2eEnv();
    test.skip(!password, 'E2E_USER_PASSWORD is not set');
    const existing = await data.registerUser('dup');
    const context = await browser.newContext();
    const page = await context.newPage();
    try {
      await page.goto(appPath('/register'));
      await fillRegisterSteps(page, account(existing.email, password ?? ''));
      for (const name of REQUIRED) await page.getByRole('checkbox', { name }).check();
      await page.getByRole('button', { name: 'Create account' }).click();
      await expect(
        page.getByText(/An account with this email already exists/).first(),
      ).toBeVisible();
      // The error sends the person back to the step that holds the email.
      await expect(page.getByTestId('register-step-2')).toBeVisible();
      await expect(page).toHaveURL(/\/register/);
    } finally {
      await context.close();
    }
  });

  test('the filled registration screen passes the layout audit', async ({ page, audit }) => {
    await page.goto(appPath('/register'));
    await expect(page.getByRole('heading', { name: 'Create account' })).toBeVisible();
    await fillRegisterStep1(page, account(uniqueEmail(), 'Secretive-12345'));
    await page.getByTestId('register-next').click();
    await page.getByLabel(/^Password/).fill('Secretive-12345');
    await page.getByLabel(/^Confirm password/).fill('other');
    await expect(page.getByText('The passwords do not match')).toBeVisible();
    await audit(page, { template: 'split', name: 'register-errors' });
  });
});
