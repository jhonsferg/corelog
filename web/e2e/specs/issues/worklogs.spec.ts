import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';
import { projectWithIssue } from './issue-fixtures.ts';

test.describe('time tracking', () => {
  test('a member logs time, sees it in the list and in the timesheet, and deletes it', async ({
    as,
    api,
    data,
  }) => {
    const { issue } = await projectWithIssue(api, data, 'wl');
    const page = await as('member');
    await page.goto(appPath(`/browse/${issue.key}`));

    await page.getByTestId('log-work-open').click();
    await page.getByRole('textbox', { name: /Time spent/ }).fill('1h 30m');
    await expect(page.getByText('= 1h 30m')).toBeVisible();
    await page.getByRole('textbox', { name: 'Description' }).fill('Test work');
    await page.getByTestId('log-work-submit').click();
    await expect(page.getByText('Time logged').first()).toBeVisible();

    const item = page.getByTestId('worklog-item').first();
    await expect(item).toContainText('1h 30m');
    await expect(item).toContainText('Test work');
    await expect(page.getByTestId('time-spent')).toHaveText('1h 30m');

    // The timesheet of the week shows the issue with its time.
    await page.goto(appPath('/timesheet'));
    const row = page.getByTestId('timesheet-row').filter({ hasText: issue.key });
    await expect(row).toBeVisible();
    await expect(row).toContainText('1h 30m');
    await expect(page.getByTestId('timesheet-total')).toContainText('1h 30m');

    // Delete from the issue.
    await page.goto(appPath(`/browse/${issue.key}`));
    await page.getByRole('button', { name: 'Delete entry' }).first().click();
    await page.getByRole('button', { name: 'Delete', exact: true }).click();
    await expect(page.getByTestId('worklog-item')).toHaveCount(0);
  });

  test('an invalid duration text is explained and not sent', async ({ as, api, data }) => {
    const { issue } = await projectWithIssue(api, data, 'wlbad');
    const page = await as('member');
    await page.goto(appPath(`/browse/${issue.key}`));
    await page.getByTestId('log-work-open').click();
    await page.getByRole('textbox', { name: /Time spent/ }).fill('mucho');
    await expect(page.getByRole('alert').filter({ hasText: 'weeks, days, hours' })).toBeVisible();
    await page.getByTestId('log-work-submit').click();
    await expect(page.getByTestId('worklog-error')).toBeVisible();
  });

  test('the lead edits the original estimate and the progress updates', async ({
    as,
    api,
    data,
  }) => {
    const { issue } = await projectWithIssue(api, data, 'wlest');
    const page = await as('lead');
    await page.goto(appPath(`/browse/${issue.key}`));
    await page.getByRole('button', { name: /Original estimate/ }).click();
    await page.getByRole('textbox', { name: /Original estimate/ }).fill('2d');
    await page.keyboard.press('Enter');
    await expect(page.getByText('Estimate updated').first()).toBeVisible();
    await expect(page.getByTestId('issue-worklogs')).toContainText('2d');
  });
});
