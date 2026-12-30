import { expect, test } from '../../fixtures/test.ts';
import { appPath } from '../../lib/paths.ts';
import { projectWithIssue } from './issue-fixtures.ts';

test.describe('issue comments', () => {
  test('a member comments mentioning someone, reacts, replies and edits', async ({
    as,
    api,
    data,
  }) => {
    const { issue } = await projectWithIssue(api, data, 'cmt');
    const page = await as('member');
    await page.goto(appPath(`/browse/${issue.key}`));

    await page.getByRole('tab', { name: /Comments/ }).click();
    await page.getByTestId('comment-open').click();
    const editor = page.getByRole('textbox', { name: 'New comment' });
    await editor.click();
    await page.keyboard.type('Check this @lead');
    const suggestion = page.getByRole('option').filter({ hasText: /lead/i }).first();
    await expect(suggestion).toBeVisible();
    await suggestion.click();
    await page.keyboard.type(' please');
    await page.getByTestId('comment-submit').click();

    const comment = page.getByTestId('comment').filter({ hasText: 'Check this' }).first();
    await expect(comment).toBeVisible();
    await expect(comment).toContainText('please');

    // Reaction toggles on and off.
    await comment.getByRole('button', { name: 'Add reaction' }).click();
    await page.getByRole('button', { name: 'Like', exact: true }).click();
    const reaction = comment.getByRole('button', { name: /Like: 1/ });
    await expect(reaction).toHaveAttribute('aria-pressed', 'true');
    await reaction.click();
    await expect(comment.getByRole('button', { name: /Like: / })).toHaveCount(0);

    // Reply in the thread.
    await comment.getByRole('button', { name: 'Reply' }).click();
    await page.getByRole('textbox', { name: 'Reply to the comment' }).click();
    await page.keyboard.type('E2E reply');
    await page.getByRole('button', { name: 'Reply', exact: true }).last().click();
    await expect(page.getByTestId('comment').filter({ hasText: 'E2E reply' })).toBeVisible();

    // Edit leaves the marker.
    await comment.getByRole('button', { name: 'Edit' }).first().click();
    await page.getByRole('textbox', { name: 'Edit comment' }).click();
    await page.keyboard.type(' (editado)');
    await page.getByRole('button', { name: 'Save' }).click();
    await expect(comment.getByRole('button', { name: 'View the edit history' })).toBeVisible();
  });

  test('the history groups the changes of one update', async ({ as, api, data }) => {
    const { owner, issue } = await projectWithIssue(api, data, 'hist');
    const changed = await owner.patch(`issues/${issue.id}`, {
      data: { story_points: 3, summary: 'New title' },
    });
    expect(changed.ok()).toBe(true);
    const page = await as('viewer');
    await page.goto(appPath(`/browse/${issue.key}`));
    await page.getByRole('tab', { name: 'History' }).click();
    const entry = page.getByTestId('issue-conversation').locator('li[data-kind="history"]').first();
    await expect(entry).toContainText('Story points');
    await expect(entry).toContainText('Summary');
  });

  test('a viewer does not see the comment composer', async ({ as, api, data }) => {
    const { issue } = await projectWithIssue(api, data, 'cmtro');
    const page = await as('viewer');
    await page.goto(appPath(`/browse/${issue.key}`));
    await expect(page.getByTestId('issue-conversation')).toBeVisible();
    await expect(page.getByTestId('comment-open')).toHaveCount(0);
  });
});
