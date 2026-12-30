import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';

test.describe('legal documents (platform administration)', () => {
  test('the administrator sees the current documents and the consent audit', async ({ as }) => {
    const page = await as('admin');
    await page.goto(appPath('/organization/legal'));
    await expect(page.getByRole('heading', { name: 'Legal documents' }).first()).toBeVisible();
    await expect(page.getByText('Privacy policy', { exact: true }).first()).toBeVisible();
    await expect(page.getByText('Terms of use', { exact: true }).first()).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Consent audit' })).toBeVisible();
  });

  test('the publisher has a preview and asks for confirmation; cancelling publishes nothing', async ({
    as,
    api,
  }) => {
    const admin = await api('admin');
    const before = (await (await admin.get('admin/legal/documents')).json()) as { data: unknown[] };
    const page = await as('admin');
    await page.goto(appPath('/organization/legal'));
    await page.getByRole('button', { name: 'Publish new version' }).first().click();

    const dialog = page.getByRole('dialog', { name: 'Publish new version' });
    await expect(dialog).toBeVisible();
    await dialog
      .getByRole('textbox', { name: 'Text (Markdown)' })
      .fill('## Clause\n\nText **for testing**');
    await dialog.getByText('Preview', { exact: true }).click();
    await expect(dialog.getByTestId('legal-preview').locator('h2')).toHaveText('Clause');
    await expect(dialog.getByTestId('legal-preview').locator('strong')).toHaveText('for testing');

    await dialog.getByRole('button', { name: 'Publish', exact: true }).click();
    const confirm = page.getByRole('dialog', { name: 'Publish this version?' });
    await expect(confirm).toContainText(/You are about to publish version \d+/);
    await confirm.getByRole('button', { name: 'Cancel' }).click();
    await expect(confirm).toBeHidden();
    await dialog.getByRole('button', { name: 'Cancel' }).click();
    await expect(dialog).toBeHidden();

    const after = (await (await admin.get('admin/legal/documents')).json()) as { data: unknown[] };
    expect(after.data.length).toBe(before.data.length);
  });

  test('a member without permissions cannot enter the page', async ({ as }) => {
    const page = await as('member');
    await page.goto(appPath('/organization/legal'));
    await expect(page.getByRole('heading', { name: 'Legal documents' })).toHaveCount(0);
  });

  test('the page passes the layout audit', async ({ as, audit }) => {
    const page = await as('admin');
    await page.goto(appPath('/organization/legal'));
    await expect(page.getByText('Published documents')).toBeVisible();
    await expect(page.getByText('Privacy policy', { exact: true }).first()).toBeVisible();
    await audit(page, { template: 'wide', name: 'legal-admin' });
  });
});
