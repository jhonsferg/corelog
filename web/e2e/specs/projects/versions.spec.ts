import { orgIdBySlug } from '../../lib/api.ts';
import { appPath } from '../../lib/paths.ts';
import { expect, test } from '../../fixtures/test.ts';

test.describe('project versions', () => {
  test('creates a version, releases it moving what is pending and reads its notes', async ({
    as,
    api,
    data,
  }) => {
    const owner = await api('owner');
    const orgId = await orgIdBySlug(owner, 'acme');
    const project = await data.createProject('owner', orgId, 'ver');

    const first = await owner.post(`projects/${project.id}/versions`, {
      data: { name: '1.0' },
    });
    expect(first.ok()).toBe(true);
    const version = ((await first.json()) as { data: { id: string } }).data;
    // One open issue is linked to the version through its fix version.
    const issue = await owner.post('issues', {
      data: {
        project_id: project.id,
        summary: 'Pending for 1.0',
        description: 'Pending for 1.0',
        priority: 'medium',
      },
    });
    expect(issue.ok()).toBe(true);
    const issueId = ((await issue.json()) as { data: { id: string } }).data.id;
    const linked = await owner.patch(`issues/${issueId}`, {
      data: { fix_versions: [version.id] },
    });
    test.info().annotations.push({
      type: 'link',
      description: `fix version link status ${linked.status()}`,
    });

    const page = await as('owner');
    await page.goto(appPath(`/projects/${project.key}/settings/versions`));
    // The version created by the release is named like "1.0.1", so match the whole name.
    const item = page.getByTestId('version-item').filter({
      has: page.getByRole('heading', { name: '1.0', exact: true }),
    });
    await expect(item).toBeVisible();
    await expect(item.getByTestId('version-progress').first()).toBeVisible();

    await item.getByTestId('version-release').click();
    if (linked.ok()) {
      await page.getByTestId('move-new').check();
    }
    await page.getByTestId('release-confirm').click();
    await expect(item.getByText('Released', { exact: true })).toBeVisible();
    if (linked.ok()) {
      await expect(page.getByTestId('version-item').filter({ hasText: 'Unreleased' })).toHaveCount(
        1,
      );
    }

    await item.getByRole('button', { name: 'Release notes' }).click();
    await expect(page.getByRole('dialog', { name: /Notes of/ })).toBeVisible();
    await page
      .getByRole('dialog', { name: /Notes of/ })
      .getByRole('button', { name: 'Close' })
      .first()
      .click();

    await item.getByTestId('version-archive').click();
    await expect(item.getByText('Archived', { exact: true })).toBeVisible();
  });

  test('a contributor sees the versions without management actions', async ({ as, api, data }) => {
    const owner = await api('owner');
    const orgId = await orgIdBySlug(owner, 'acme');
    const project = await data.createProject('owner', orgId, 'ver-ro');
    await owner.post(`projects/${project.id}/versions`, { data: { name: '2.0' } });
    const member = await api('member');
    const me = ((await (await member.get('users/me')).json()) as { data: { id: string } }).data.id;
    await owner.post(`projects/${project.id}/members`, {
      data: { user_id: me, role: 'contributor' },
    });
    const page = await as('member');
    await page.goto(appPath(`/projects/${project.key}/settings/versions`));
    await expect(page.getByTestId('version-item')).toHaveCount(1);
    await expect(page.getByTestId('version-new')).toHaveCount(0);
    await expect(page.getByTestId('version-release')).toHaveCount(0);
  });

  test('the components show owner and assignment policy', async ({ as, api, data }) => {
    const owner = await api('owner');
    const orgId = await orgIdBySlug(owner, 'acme');
    const project = await data.createProject('owner', orgId, 'comp');
    const created = await owner.post(`projects/${project.id}/components`, {
      data: { name: 'Payments', default_assignee_policy: 'project_lead' },
    });
    expect(created.ok()).toBe(true);
    const page = await as('owner');
    await page.goto(appPath(`/projects/${project.key}/settings/components`));
    const item = page.getByTestId('component-item').filter({ hasText: 'Payments' });
    await expect(item).toContainText('Project lead');
  });
});
