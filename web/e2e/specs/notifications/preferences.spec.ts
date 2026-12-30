import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';

test.describe('notification preferences of the person', () => {
  test('saves the email mode and the own actions option, and they persist on reload', async ({
    as,
    api,
  }) => {
    const member = await api('member');
    const page = await as('member');
    try {
      await page.goto(appPath('/profile/notifications'));
      await expect(page.getByTestId('notifications-digest-note')).toContainText('08:00 UTC');

      await page.getByRole('combobox', { name: 'Email' }).click();
      await page.getByRole('option', { name: 'Daily digest', exact: true }).click();
      await page
        .locator('p-toggleswitch:has(input[aria-label="Notify me of my own actions"])')
        .click();
      await expect(page.getByRole('status').filter({ hasText: 'own actions' })).toBeVisible();

      const saved = await member.get('notifications/preferences');
      expect(((await saved.json()) as { data: unknown }).data).toMatchObject({
        email: 'daily',
        notify_own_actions: true,
      });

      await page.reload();
      await expect(page.getByRole('combobox', { name: 'Email' })).toContainText('Daily digest');
      await expect(page.getByRole('switch', { name: 'Notify me of my own actions' })).toBeChecked();
    } finally {
      await member.put('notifications/preferences', {
        data: { in_app: true, email: 'immediate', notify_own_actions: false },
      });
    }
  });

  test('the section passes the layout audit', async ({ as, audit }) => {
    const page = await as('member');
    await page.goto(appPath('/profile/notifications'));
    await expect(page.getByTestId('notifications-digest-note')).toBeVisible();
    await audit(page, { template: 'content', name: 'notification-preferences' });
  });
});
