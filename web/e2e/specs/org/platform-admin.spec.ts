import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';

test.describe('platform administration: mail and jobs', () => {
  test('the administrator sees the mail queue, filters by status and turns on refresh', async ({
    as,
  }) => {
    const page = await as('admin');
    await page.goto(appPath('/organization/email-outbox'));
    await expect(page.getByRole('heading', { name: 'Cola de correo', exact: true })).toBeVisible();
    await expect(page.getByRole('switch', { name: 'Actualizar automáticamente' })).toBeChecked();
    await expect(page.getByTestId('outbox-auto')).toContainText('Actualizar cada 10 s');

    await page.getByTestId('outbox-filter').getByText('Fallidos', { exact: true }).click();
    await expect(
      page.getByTestId('outbox-filter').locator('[aria-pressed="true"], [aria-checked="true"]'),
    ).toContainText('Fallidos');
    await page.getByTestId('outbox-refresh').getByRole('button').click();
    await expect(page.getByRole('heading', { name: 'Cola de correo', exact: true })).toBeVisible();
  });

  test('the administrator sees the scheduled jobs with their last run', async ({ as }) => {
    const page = await as('admin');
    await page.goto(appPath('/organization/jobs'));
    await expect(
      page.getByRole('heading', { name: 'Trabajos programados', exact: true }),
    ).toBeVisible();
    await expect(page.getByText('email-outbox', { exact: true }).first()).toBeVisible();
    await expect(page.getByText('Correcta').first()).toBeVisible();
  });

  test('someone who does not administer the platform sees the access denied page', async ({
    as,
  }) => {
    const page = await as('owner');
    for (const path of ['/organization/email-outbox', '/organization/jobs']) {
      await page.goto(appPath(path));
      await expect(page).toHaveURL(/\/403$/);
      await expect(page.getByRole('heading', { name: 'Cola de correo' })).toHaveCount(0);
    }
  });

  test('the pages pass the layout audit', async ({ as, audit }) => {
    const page = await as('admin');
    await page.goto(appPath('/organization/email-outbox'));
    await expect(page.getByRole('heading', { name: 'Cola de correo', exact: true })).toBeVisible();
    await audit(page, { template: 'wide', name: 'email-outbox' });
    await page.goto(appPath('/organization/jobs'));
    await expect(
      page.getByRole('heading', { name: 'Trabajos programados', exact: true }),
    ).toBeVisible();
    await audit(page, { template: 'wide', name: 'scheduled-jobs' });
  });
});
