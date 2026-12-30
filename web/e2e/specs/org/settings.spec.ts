import { appPath } from '../../lib/paths.ts';
import { orgIdBySlug } from '../../lib/api.ts';
import { pickSelectOption } from '../../lib/ui.ts';
import { expect, test } from '../../fixtures/test.ts';

const ACME_PATH = '/organization/settings';

test.describe('organization settings', () => {
  test('owner changes the default visibility and sees it after reload', async ({ as, api }) => {
    const owner = await api('owner');
    const acme = await orgIdBySlug(owner, 'acme');
    const before = (
      (await (await owner.get(`organizations/${acme}`)).json()) as {
        data: { settings: { default_project_visibility: string } };
      }
    ).data.settings.default_project_visibility;
    const target = before === 'private' ? 'open' : 'private';
    const label =
      target === 'private' ? 'Private: only for those added' : 'Open: visible to all members';

    try {
      const page = await as('owner');
      await page.goto(appPath(ACME_PATH));
      await pickSelectOption(page, 'Default project visibility', label);
      await page.getByRole('button', { name: 'Save changes' }).click();
      await expect(page.getByText('Settings saved')).toBeVisible();

      await page.reload();
      await expect(
        page.getByRole('combobox', { name: 'Default project visibility' }),
      ).toBeVisible();
      await expect(page.getByText(label, { exact: true })).toBeVisible();
      const after = (
        (await (await owner.get(`organizations/${acme}`)).json()) as {
          data: { settings: { default_project_visibility: string } };
        }
      ).data.settings.default_project_visibility;
      expect(after).toBe(target);
    } finally {
      await owner.patch(`organizations/${acme}`, {
        data: { settings: { default_project_visibility: before } },
      });
    }
  });

  test('owner sees the danger zone', async ({ as }) => {
    const page = await as('owner');
    await page.goto(appPath(ACME_PATH));
    await expect(page.getByRole('heading', { name: 'Danger zone' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Delete organization' })).toBeVisible();
  });

  test('orgadmin sees the settings but not the owner actions', async ({ as }) => {
    const page = await as('orgadmin');
    await page.goto(appPath(ACME_PATH));
    await expect(page.getByRole('heading', { name: 'Organization settings' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Delete organization' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Transfer ownership' })).toHaveCount(0);
    await expect(
      page.getByText('Only the owner can transfer ownership or delete the organization.'),
    ).toBeVisible();
  });

  for (const role of ['member', 'guest'] as const) {
    test(`${role} gets the 403 page`, async ({ as }) => {
      const page = await as(role);
      await page.goto(appPath(ACME_PATH));
      await expect(
        page.getByRole('heading', { name: 'You do not have access to this page' }),
      ).toBeVisible();
    });
  }

  test('the API refuses the policy change to a member', async ({ api }) => {
    const member = await api('member');
    const acme = await orgIdBySlug(member, 'acme');
    const response = await member.patch(`organizations/${acme}`, {
      data: { settings: { who_can_create_teams: 'admins' } },
    });
    expect(response.status()).toBe(403);
  });
});
