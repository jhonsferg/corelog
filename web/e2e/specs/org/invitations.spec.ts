import { appPath } from '../../lib/paths.ts';
import { orgIdBySlug } from '../../lib/api.ts';
import { readE2eEnv } from '../../lib/env.ts';
import { expect, test } from '../../fixtures/test.ts';

const INVITATIONS_PATH = '/organization/invitations';

/** Unique address on the test domain; invitations are revoked or cleaned up, never reused. */
function freshEmail(): string {
  return `e2e.inv.${Math.random().toString(36).slice(2, 10)}@corelog.test`;
}

test.describe('organization invitations', () => {
  test('owner creates an invitation and copies its link', async ({ as, api, data }) => {
    const email = freshEmail();
    const page = await as('owner');
    await page
      .context()
      .grantPermissions(['clipboard-read', 'clipboard-write'], { origin: readE2eEnv().baseURL });
    await page.goto(appPath(INVITATIONS_PATH));
    await page.getByLabel('Email addresses').fill(email);
    await page.getByRole('button', { name: 'Send invitations' }).click();
    await expect(page.getByText('Invitation created')).toBeVisible();
    await expect(page.getByText(email).first()).toBeVisible();

    await page.getByRole('button', { name: `Copy link of ${email}` }).click();
    await expect(page.getByText('Link copied')).toBeVisible();

    // The invitation is revoked when the test ends, so reruns never collide on the address.
    const owner = await api('owner');
    const acme = await orgIdBySlug(owner, 'acme');
    const listed = (await (await owner.get(`organizations/${acme}/invitations`)).json()) as {
      data: Array<{ id: string; email: string }>;
    };
    const created = listed.data.find((invite) => invite.email === email);
    expect(created, 'the new invitation must be listed').toBeTruthy();
    data.track('owner', `organizations/${acme}/invitations/${created?.id}`);
  });

  test('owner resends a pending invitation (new link)', async ({ as, api, data }, testInfo) => {
    test.skip(
      (testInfo.project.use.viewport?.width ?? 0) < 900,
      'row actions are listed in the table, which becomes cards below 900px',
    );
    const email = freshEmail();
    const acme = await orgIdBySlug(await api('owner'), 'acme');
    await data.inviteUser('owner', acme, email, 'member');
    const page = await as('owner');
    await page.goto(appPath(INVITATIONS_PATH));
    await expect(page.getByText(email).first()).toBeVisible();
    await page
      .getByRole('row')
      .filter({ hasText: email })
      .getByRole('button', { name: 'Row actions' })
      .click();
    await page.getByRole('menuitem', { name: 'Resend (new link)' }).click();
    await expect(
      page.getByText('New link generated. The previous one no longer works.'),
    ).toBeVisible();
  });

  test('owner revokes a pending invitation', async ({ as, api, data }, testInfo) => {
    test.skip(
      (testInfo.project.use.viewport?.width ?? 0) < 900,
      'row actions are listed in the table, which becomes cards below 900px',
    );
    const email = freshEmail();
    const acme = await orgIdBySlug(await api('owner'), 'acme');
    await data.inviteUser('owner', acme, email, 'guest');
    const page = await as('owner');
    await page.goto(appPath(INVITATIONS_PATH));
    await expect(page.getByText(email).first()).toBeVisible();
    await page
      .getByRole('row')
      .filter({ hasText: email })
      .getByRole('button', { name: 'Row actions' })
      .click();
    await page.getByRole('menuitem', { name: 'Revoke' }).click();
    await page.getByRole('dialog').getByRole('button', { name: 'Revoke' }).click();
    await expect(page.getByText('Invitation revoked')).toBeVisible();
  });

  for (const role of ['member', 'guest'] as const) {
    test(`${role} gets the 403 page in invitations`, async ({ as }) => {
      const page = await as(role);
      await page.goto(appPath(INVITATIONS_PATH));
      await expect(
        page.getByRole('heading', { name: 'You do not have access to this page' }),
      ).toBeVisible();
    });
  }
});
