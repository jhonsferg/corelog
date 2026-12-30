import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';
import { projectWithIssue } from './issue-fixtures.ts';

test.describe('create issue', () => {
  test('the dialog creates an issue, offers to create another and to open it', async ({
    as,
    api,
    data,
  }) => {
    const { project } = await projectWithIssue(api, data, 'crt');
    const page = await as('member');
    await page.goto(appPath(`/projects/${project.key}/board`));

    await page.getByRole('button', { name: 'Create', exact: true }).click();
    const dialog = page.getByRole('dialog', { name: 'Create issue' });
    await expect(dialog).toBeVisible();
    await dialog.getByRole('textbox', { name: /Summary/ }).fill('Created from the dialog');
    await dialog.getByRole('textbox', { name: 'Description' }).click();
    await page.keyboard.type('Description of the issue created in the test.');
    await dialog.getByRole('button', { name: 'Create issue' }).click();

    await expect(page.getByRole('dialog', { name: 'Issue created' })).toBeVisible();
    await page.getByRole('button', { name: 'Create another' }).click();
    await expect(page.getByRole('dialog', { name: 'Create issue' })).toBeVisible();
    await expect(page.getByRole('textbox', { name: /Summary/ })).toHaveValue('');
  });

  test('the c shortcut opens the dialog and a required project field blocks submitting', async ({
    as,
    api,
    data,
  }) => {
    const { owner, project } = await projectWithIssue(api, data, 'crtreq');
    const acme = (await (await owner.get('organizations')).json()) as {
      data: { id: string; slug: string }[];
    };
    const orgId = acme.data.find((org) => org.slug === 'acme')?.id ?? '';
    const created = await owner.post(`organizations/${orgId}/custom-fields`, {
      data: { name: data.uniqueName('cf').slice(0, 30), type: 'text' },
    });
    expect(created.ok(), 'creating the custom field').toBe(true);
    const field = ((await created.json()) as { data: { id: string; name: string } }).data;
    data.track('owner', `organizations/${orgId}/custom-fields/${field.id}`);
    const contexts = await owner.put(`organizations/${orgId}/custom-fields/${field.id}/contexts`, {
      data: { contexts: [{ project_id: project.id, issue_type_id: null, required: true }] },
    });
    expect(contexts.ok(), 'adding the context').toBe(true);

    const page = await as('member');
    await page.goto(appPath(`/projects/${project.key}/board`));
    await expect(page.getByRole('main')).toBeVisible();
    const dialog = page.getByRole('dialog', { name: 'Create issue' });
    // The shell registers its shortcuts after the first render: press until it answers.
    await expect(async () => {
      await page.keyboard.press('c');
      await expect(dialog).toBeVisible({ timeout: 1000 });
    }).toPass();
    await expect(dialog.getByText(field.name)).toBeVisible();
    await dialog.getByRole('textbox', { name: /Summary/ }).fill('With required field');
    await dialog.getByRole('textbox', { name: 'Description' }).click();
    await page.keyboard.type('Description long enough for the test.');
    await dialog.getByRole('button', { name: 'Create issue' }).click();
    await expect(dialog.getByRole('alert')).toContainText(`Fill in the field "${field.name}"`);

    await dialog.getByRole('textbox', { name: field.name }).fill('Value');
    await dialog.getByRole('textbox', { name: field.name }).blur();
    await dialog.getByRole('button', { name: 'Create issue' }).click();
    await expect(page.getByRole('dialog', { name: 'Issue created' })).toBeVisible();
  });
});
