import { type APIRequestContext, type Page } from '@playwright/test';

import { orgIdBySlug } from '../../lib/api.ts';
import { appPath } from '../../lib/paths.ts';
import { expect, test, type DataHelpers } from '../../fixtures/test.ts';
import type { RoleKey } from '../../fixtures/roles.ts';

interface Project {
  readonly id: string;
  readonly key: string;
  readonly name: string;
}

async function userIdOf(client: APIRequestContext): Promise<string> {
  const response = await client.get('users/me');
  return ((await response.json()) as { data: { id: string } }).data.id;
}

/**
 * A throwaway project led by the owner, with the member as contributor and the viewer as observer.
 * It is created through the API and removed after each test.
 */
async function projectWithTeam(
  api: (role?: RoleKey) => Promise<APIRequestContext>,
  data: DataHelpers,
): Promise<Project> {
  const owner = await api('owner');
  const acme = await orgIdBySlug(owner, 'acme');
  const key = `E${Math.random().toString(36).slice(2, 6).toUpperCase()}`;
  const response = await owner.post('projects', {
    data: {
      organization_id: acme,
      key,
      name: `e2e-settings-${key.toLowerCase()}`,
      type: 'scrum',
      visibility: 'open',
    },
  });
  expect(response.ok(), 'creating the throwaway project').toBeTruthy();
  const project = ((await response.json()) as { data: Project }).data;
  data.trackProject('owner', project);
  for (const [role, projectRole] of [
    ['member', 'contributor'],
    ['viewer', 'viewer'],
  ] as const) {
    const userId = await userIdOf(await api(role));
    const added = await owner.post(`projects/${project.id}/members`, {
      data: { user_id: userId, role: projectRole },
    });
    expect(added.ok(), `adding ${role} to the project`).toBeTruthy();
  }
  return project;
}

function settingsPath(project: Project, section: string): string {
  return appPath(`/projects/${project.key}/settings/${section}`);
}

async function savedToast(page: Page, text: string): Promise<void> {
  await expect(page.getByText(text, { exact: false }).first()).toBeVisible();
}

test.describe('project settings', () => {
  test('lead edits, contributor only reads and viewer cannot enter', async ({ as, api, data }) => {
    const project = await projectWithTeam(api, data);

    const lead = await as('owner');
    await lead.goto(settingsPath(project, 'details'));
    await expect(lead.getByRole('heading', { name: 'Settings', exact: true })).toBeVisible();
    const name = lead.getByTestId('details-name');
    await expect(name).toBeEnabled();
    await expect(lead.getByRole('button', { name: 'Save changes' })).toBeDisabled();
    await name.fill(`${project.name} v2`);
    await lead.getByRole('button', { name: 'Save changes' }).click();
    await savedToast(lead, 'Project details saved');

    const member = await as('member');
    await member.goto(settingsPath(project, 'details'));
    await expect(member.getByTestId('settings-readonly')).toContainText('Read only');
    await expect(member.getByTestId('details-name')).toBeDisabled();
    await expect(member.getByRole('button', { name: 'Save changes' })).toHaveCount(0);

    const viewer = await as('viewer');
    await viewer.goto(settingsPath(project, 'details'));
    await expect(viewer.getByText('You do not have access to the settings')).toBeVisible();
  });

  test('the lead adds a person and cannot leave the project without a lead', async ({
    as,
    api,
    data,
  }) => {
    const project = await projectWithTeam(api, data);
    const page = await as('owner');
    await page.goto(settingsPath(project, 'access'));
    await expect(page.getByRole('button', { name: /Remove Member User/ })).toBeVisible();

    // The only lead cannot be demoted: the server refuses and the page explains it.
    await page.getByRole('combobox', { name: 'Role of Owner User' }).click();
    await page.getByRole('option', { name: 'Viewer', exact: true }).click();
    await expect(page.getByTestId('access-error')).toContainText('at least one lead');

    await page.getByRole('button', { name: /Remove Viewer User/ }).click();
    await page.getByRole('button', { name: 'Remove', exact: true }).click();
    await savedToast(page, 'left the project');
    await expect(page.getByRole('button', { name: /Remove Viewer User/ })).toHaveCount(0);
  });

  test('permission matrix: preview, save and restore the standard', async ({ as, api, data }) => {
    const project = await projectWithTeam(api, data);
    const page = await as('owner');
    await page.goto(settingsPath(project, 'permissions'));
    await expect(page.getByTestId('permissions-default-state')).toContainText(
      'Standard permissions',
    );

    // The lead's own protected permissions are locked.
    await expect(page.getByTestId('perm-manage_members-lead')).toBeDisabled();

    const box = page.getByTestId('perm-create_issue-viewer');
    await expect(box).not.toBeChecked();
    await box.check();
    await page.getByTestId('permissions-save').click();
    await expect(page.getByTestId('permissions-diff')).toContainText('Create issues');
    await expect(page.getByTestId('permissions-diff')).toContainText('Viewer');
    await page.getByTestId('permissions-confirm').click();
    await savedToast(page, 'Permissions saved');
    await expect(page.getByTestId('permissions-default-state')).toContainText('Custom');
    await expect(page.getByTestId('perm-create_issue-viewer')).toBeChecked();

    await page.getByTestId('permissions-reset').click();
    await expect(page.getByTestId('permissions-diff')).toContainText('Create issues');
    await page.getByTestId('permissions-confirm').click();
    await savedToast(page, 'The standard permissions were restored');
    await expect(page.getByTestId('permissions-default-state')).toContainText(
      'Standard permissions',
    );
    await expect(page.getByTestId('perm-create_issue-viewer')).not.toBeChecked();
  });

  test('archive and restore with confirmation', async ({ as, api, data }) => {
    const project = await projectWithTeam(api, data);
    const page = await as('owner');
    await page.goto(settingsPath(project, 'danger'));

    await page.getByTestId('danger-archive').getByRole('button').click();
    await expect(page.getByRole('dialog')).toContainText('read only');
    await page.getByRole('dialog').getByRole('button', { name: 'Archive' }).click();
    await expect(page.getByTestId('settings-archived')).toContainText('Project archived');

    await page.getByTestId('danger-archive').getByRole('button').click();
    await page.getByRole('dialog').getByRole('button', { name: 'Restore' }).click();
    await expect(page.getByTestId('settings-archived')).toHaveCount(0);
    await expect(page.getByTestId('danger-archive')).toContainText('Archive project');
  });

  test('deleting asks to type the name and goes back to the project list', async ({
    as,
    api,
    data,
  }) => {
    const project = await projectWithTeam(api, data);
    const page = await as('owner');
    await page.goto(settingsPath(project, 'danger'));

    await page.getByTestId('danger-delete').getByRole('button').click();
    const dialog = page.getByRole('dialog');
    const confirm = dialog.getByRole('button', { name: 'Delete project' });
    await expect(confirm).toBeDisabled();
    await dialog.getByRole('textbox').fill(project.name.toUpperCase());
    await expect(confirm).toBeDisabled();
    await dialog.getByRole('textbox').fill(project.name);
    await expect(confirm).toBeEnabled();
    await confirm.click();

    await expect(page).toHaveURL(/\/projects$/);
  });
});
