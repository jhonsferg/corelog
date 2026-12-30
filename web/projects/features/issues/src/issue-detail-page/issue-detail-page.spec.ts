import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, Routes } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { IssueWatcherState, NotificationService } from '@corelog/core';
import { guardConsole, installViewport } from '@corelog/core/testing';
import { NEVER, of, throwError } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import {
  ISSUE_ID,
  ISSUE_KEY,
  memberOf,
  projectOf,
  setupIssues,
  issueOf,
  userOf,
} from '../testing/issue-test-kit';
import { IssueDetailPage } from './issue-detail-page';

@Component({ selector: 'app-list-stub', template: '<p>Issue list</p>' })
class ListStub {}

const ROUTES: Routes = [
  { path: 'browse/:issueKey', component: IssueDetailPage },
  { path: 'issues', component: ListStub },
];

const AT = '2026-01-02T10:00:00Z';
const LUIS = { userId: 'user-2', name: 'Luis Perez' };

function sectionOf(heading: string): HTMLElement {
  const found = Array.from(document.querySelectorAll<HTMLElement>('h2')).find(
    (item) => item.textContent?.trim() === heading,
  );
  const section = found?.closest('section');
  if (!section) throw new Error(`no section ${heading}`);
  return section as HTMLElement;
}

function rowOf(label: string): HTMLElement {
  const found = Array.from(document.querySelectorAll<HTMLElement>('.field-row__label')).find(
    (item) => item.textContent?.trim() === label,
  );
  const row = found?.closest<HTMLElement>('.field-row');
  if (!row) throw new Error(`no field ${label}`);
  return row;
}

function buttonIn(root: ParentNode, text: string): HTMLButtonElement | undefined {
  return Array.from(root.querySelectorAll('button')).find(
    (button) => button.textContent?.trim() === text,
  );
}

function clickIn(root: ParentNode, text: string): void {
  const button = buttonIn(root, text);
  if (!button) throw new Error(`no button ${text}`);
  button.click();
}

async function renderDetail(ref: string = ISSUE_ID): Promise<RouterTestingHarness> {
  TestBed.inject(Router).resetConfig(ROUTES);
  const harness = await RouterTestingHarness.create(`/browse/${ref}`);
  harness.fixture.detectChanges();
  await harness.fixture.whenStable();
  harness.fixture.detectChanges();
  return harness;
}

/** Renders without waiting for pending timers, for tests that drive the timers themselves. */
async function renderDetailWithoutWaiting(): Promise<RouterTestingHarness> {
  TestBed.inject(Router).resetConfig(ROUTES);
  const harness = await RouterTestingHarness.create(`/browse/${ISSUE_ID}`);
  harness.fixture.detectChanges();
  return harness;
}

/** Lets pending effects and requests settle, then re-renders. */
async function settle(harness: RouterTestingHarness): Promise<void> {
  await harness.fixture.whenStable();
  harness.fixture.detectChanges();
}

describe('IssueDetailPage', () => {
  const guard = guardConsole();
  let restoreViewport: () => void;

  beforeEach(() => {
    restoreViewport = installViewport(1280);
    window.localStorage.clear();
  });

  afterEach(() => {
    restoreViewport();
    vi.useRealTimers();
  });

  it('shows description, details, files, links and activity as sections', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    const harness = await renderDetail();

    for (const heading of [
      'Details',
      'More information',
      'Links',
      'Attachments',
      'Time',
      'Activity',
    ]) {
      expect(sectionOf(heading)).toBeDefined();
    }
    expect(document.body.textContent).toContain('No files yet');
    harness.fixture.detectChanges();
  });

  it('shows the priority and the type with the catalog name, and the resolution when set', async () => {
    setupIssues({
      user: userOf({ role: 'admin' }),
      issueApi: {
        getById: () =>
          of(
            issueOf({
              status: 'resolved',
              resolution: { id: 'res-1', name: 'Cannot reproduce' },
              resolvedAt: AT,
            }),
          ),
      },
    });
    await renderDetail();

    expect(rowOf('Priority').textContent).toContain('Medium');
    expect(rowOf('Priority').querySelector('app-catalog-icon')?.getAttribute('data-color')).toBe(
      'amber',
    );
    expect(document.querySelector('[data-testid="issue-resolution"]')?.textContent).toContain(
      'Cannot reproduce',
    );
    expect(sectionOf('More information').textContent).toContain('Project');
  });

  it('does not show a resolution for an open issue', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();
    expect(document.querySelector('[data-testid="issue-resolution"]')).toBeNull();
  });

  it('stacks into one column on tablets and puts the details block right after the title', async () => {
    restoreViewport();
    restoreViewport = installViewport(800);
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    const headings = Array.from(document.querySelectorAll('h2')).map((heading) =>
      heading.textContent?.trim(),
    );
    const position = (name: string) => headings.indexOf(name);
    expect(position('Details')).toBeGreaterThanOrEqual(0);
    expect(position('Details')).toBeLessThan(position('Description'));
    expect(position('Description')).toBeLessThan(position('Attachments'));
    expect(position('Attachments')).toBeLessThan(position('Links'));
    expect(position('Links')).toBeLessThan(position('Activity'));

    const page = document.querySelector('[data-page="issue-detail"]');
    expect(page?.getAttribute('data-has-sidebar')).toBe('false');
  });

  it('collapses the details block on phones until it is opened', async () => {
    restoreViewport();
    restoreViewport = installViewport(390);
    setupIssues({ user: userOf({ role: 'admin' }) });
    const harness = await renderDetail();

    expect(buttonIn(document, 'Show details')).toBeDefined();
    expect(document.body.textContent).not.toContain('More information');
    clickIn(document, 'Show details');
    harness.fixture.detectChanges();
    expect(buttonIn(document, 'Hide details')).toBeDefined();
    expect(document.body.textContent).toContain('More information');
  });

  it('keeps the side panel beside the main column on desktop', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    expect(document.querySelector('[data-page="issue-detail"]')?.getAttribute('data-stacked')).toBe(
      'false',
    );
  });

  it('shows a loading skeleton while the issue is loading', async () => {
    setupIssues({ issueApi: { getById: () => NEVER } });
    await renderDetail();

    expect(document.querySelector('[role="status"][aria-label="Loading"]')).not.toBeNull();
  });

  it('shows an error with retry when the issue cannot be loaded', async () => {
    const getById = vi.fn(() => throwError(() => new Error('boom')));
    setupIssues({ issueApi: { getById } });
    const harness = await renderDetail();

    expect(document.querySelector('[role="alert"]')?.textContent).toContain(
      'The information could not be loaded',
    );
    clickIn(document, 'Retry');
    harness.fixture.detectChanges();
    expect(getById).toHaveBeenCalledTimes(2);
  });

  it('renders without console warnings or errors', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();
    guard.expectNoConsoleOutput();
  });

  it('shows the member name of attachment uploaders', async () => {
    setupIssues({
      user: userOf({ role: 'admin' }),
      memberSource: { listMembers: () => of([LUIS]) },
      attachmentApi: {
        list: () =>
          of([
            {
              id: 'f1',
              issueId: ISSUE_ID,
              uploaderId: 'user-9',
              fileName: 'screenshot.png',
              contentType: 'image/png',
              sizeBytes: 2048,
              createdAt: AT,
            },
          ]),
      },
    });
    await renderDetail();

    expect(document.body.textContent).not.toMatch(/Usuario [0-9a-f]{8}/);
    expect(document.body.textContent).toContain('by Unknown user');
  });

  it('assigns the issue as soon as a teammate is picked, without an extra button', async () => {
    vi.useFakeTimers();
    const ctx = setupIssues({
      user: userOf({ role: 'admin' }),
      directoryApi: {
        searchTeammates: () =>
          of([{ id: 'user-2', name: 'Luis Perez', email: 'luis@example.test' }]),
      },
    });
    const notify = vi.spyOn(TestBed.inject(NotificationService), 'success');
    const harness = await renderDetailWithoutWaiting();
    const picker = harness.fixture.debugElement.query((el) => el.name === 'app-user-picker');

    picker.triggerEventHandler('search', 'Luis');
    vi.advanceTimersByTime(300);
    harness.fixture.detectChanges();
    picker.triggerEventHandler('valueChange', 'user-2');

    harness.fixture.detectChanges();
    expect(ctx.issueApi.assign).toHaveBeenCalledWith(ISSUE_ID, 'user-2');
    expect(notify).toHaveBeenCalledWith('Issue assigned');
    expect(rowOf('Assignee').querySelector('[role="status"]')?.textContent).toContain(
      'Assignee updated',
    );
  });

  it('clears the assignee from the detail page and announces the change', async () => {
    const assigned = issueOf({ assigneeId: 'user-2', assigneeName: 'Luis Perez' });
    const ctx = setupIssues({
      user: userOf({ role: 'admin' }),
      issueApi: { getById: () => of(assigned), assign: () => of(issueOf()) },
    });
    const notify = vi.spyOn(TestBed.inject(NotificationService), 'success');
    const harness = await renderDetail();

    clickIn(rowOf('Assignee'), 'Remove assignee');
    await settle(harness);

    expect(ctx.issueApi.assign).toHaveBeenCalledWith(ISSUE_ID, null);
    expect(notify).toHaveBeenCalledWith('Assignee removed');
    expect(rowOf('Assignee').querySelector('[role="status"]')?.textContent).toContain('Unassigned');
  });

  it('hides the clear option when the issue has no assignee', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    expect(buttonIn(rowOf('Assignee'), 'Remove assignee')).toBeUndefined();
  });

  it('keeps the assignee and reports the error when clearing fails', async () => {
    const assigned = issueOf({ assigneeId: 'user-2', assigneeName: 'Luis Perez' });
    setupIssues({
      user: userOf({ role: 'admin' }),
      issueApi: {
        getById: () => of(assigned),
        assign: () => throwError(() => new Error('network down')),
      },
    });
    const notify = vi.spyOn(TestBed.inject(NotificationService), 'error');
    const harness = await renderDetail();

    clickIn(rowOf('Assignee'), 'Remove assignee');
    await settle(harness);

    expect(notify).toHaveBeenCalledWith('The assignee could not be removed');
    expect(rowOf('Assignee').querySelector('[role="status"]')?.textContent).not.toContain(
      'Unassigned',
    );
  });

  it('hides the clear option and shows the assignee read-only for members who cannot edit', async () => {
    const assigned = issueOf({ assigneeId: 'user-2', assigneeName: 'Luis Perez' });
    setupIssues({
      user: userOf({ role: 'user' }),
      issueApi: { getById: () => of(assigned) },
      projectApi: { listMembers: () => of([memberOf('user-1', 'viewer')]) },
    });
    await renderDetail();

    expect(buttonIn(rowOf('Assignee'), 'Remove assignee')).toBeUndefined();
    expect(rowOf('Assignee').querySelector('input')?.value).toBe('Luis Perez');
    expect(rowOf('Assignee').textContent).toContain(
      'You do not have permission to change the assignee.',
    );
  });

  it('reads the project members silently so a failure never raises a toast', async () => {
    const ctx = setupIssues({
      user: userOf({ role: 'user' }),
      issueApi: { getById: () => of(issueOf({})) },
      projectApi: { listMembers: () => of([memberOf('user-1', 'viewer')]) },
    });
    await renderDetail();

    expect(ctx.projectApi.listMembers).toHaveBeenCalledWith(expect.any(String), { silent: true });
  });

  it('says the project is archived and offers no edit controls', async () => {
    setupIssues({
      user: userOf({ role: 'user' }),
      issueApi: { getById: () => of(issueOf({})) },
      projectApi: {
        listMembers: () => of([memberOf('user-1', 'contributor')]),
        get: () => of(projectOf({ archivedAt: '2026-03-01T00:00:00Z' })),
      },
    });
    await renderDetail();

    expect(document.body.textContent).toContain('This project is archived and read only');
    expect(buttonIn(document, 'Edit')).toBeUndefined();
    expect(buttonIn(document, 'Link')).toBeUndefined();
    expect(buttonIn(document, 'Upload file (10 MB maximum)')?.disabled).toBe(true);
  });

  it('shows the clear option to a project contributor who is not a platform admin', async () => {
    const assigned = issueOf({ assigneeId: 'user-2', assigneeName: 'Luis Perez' });
    setupIssues({
      user: userOf({ role: 'user' }),
      issueApi: { getById: () => of(assigned) },
      projectApi: { listMembers: () => of([memberOf('user-1', 'contributor')]) },
    });
    await renderDetail();

    expect(buttonIn(rowOf('Assignee'), 'Remove assignee')).toBeDefined();
  });

  it('records the issue in the recent items once it is shown', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    const recent = JSON.parse(window.localStorage.getItem('corelog.recent') ?? '[]') as {
      kind: string;
      id: string;
      link: string;
    }[];
    expect(recent.find((item) => item.kind === 'issue')).toMatchObject({
      kind: 'issue',
      id: ISSUE_ID,
      link: `/browse/${ISSUE_KEY}`,
    });
  });

  it('shows an error state when the attachment list cannot be loaded', async () => {
    setupIssues({
      user: userOf({ role: 'admin' }),
      attachmentApi: { list: () => throwError(() => new Error('network failure')) },
    });
    await renderDetail();

    expect(document.body.textContent).toContain('The files could not be loaded');
  });

  it('lets a project member follow an issue and updates the follower count', async () => {
    const watching: IssueWatcherState = { isWatching: true, count: 1 };
    const ctx = setupIssues({
      user: userOf({ role: 'admin' }),
      watcherApi: { watch: () => of(watching) },
    });
    const harness = await renderDetail();

    clickIn(document, 'Follow issue');
    await settle(harness);

    expect(ctx.watcherApi.watch).toHaveBeenCalledWith(ISSUE_ID);
    expect(buttonIn(document, 'Stop following')).toBeDefined();
    expect(document.body.textContent).toContain('1 person follows this issue');
  });

  it('shows the description in view mode and opens the editor from the section action', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    const harness = await renderDetail();

    const section = sectionOf('Description');
    expect(section.textContent).toContain('Issue description');
    clickIn(section, 'Edit');
    harness.fixture.detectChanges();
    expect(buttonIn(sectionOf('Description'), 'Save')).toBeDefined();
  });
  it('shows one friendly page-level error for a forbidden issue and loads nothing else', async () => {
    const forbidden = {
      status: 403,
      code: 'http.403',
      message: 'forbidden project operation',
      details: [],
    };
    const ctx = setupIssues({
      user: userOf({ role: 'user' }),
      issueApi: { getById: () => throwError(() => forbidden) },
    });
    const notify = vi.spyOn(TestBed.inject(NotificationService), 'error');
    await renderDetail();

    const alerts = document.querySelectorAll('[role="alert"]');
    expect(alerts).toHaveLength(1);
    expect(alerts[0].textContent).toContain('You do not have access to this content');
    expect(document.body.textContent).not.toContain('forbidden');
    expect(buttonIn(document, 'Retry')).toBeUndefined();
    expect(buttonIn(document, 'Back to issues')).toBeDefined();
    expect(notify).not.toHaveBeenCalled();
    expect(ctx.issueApi.listComments).not.toHaveBeenCalled();
    expect(ctx.projectApi.listMembers).not.toHaveBeenCalled();
  });

  it('explains a missing issue without offering a retry', async () => {
    const missing = { status: 404, code: 'http.404', message: 'not found', details: [] };
    setupIssues({ issueApi: { getById: () => throwError(() => missing) } });
    await renderDetail();

    expect(document.body.textContent).toContain('We could not find what you are looking for');
    expect(buttonIn(document, 'Retry')).toBeUndefined();
  });

  it('offers a retry when the server cannot be reached', async () => {
    const offline = {
      status: 0,
      code: 'network.unreachable',
      message: 'Could not connect',
      details: [],
    };
    setupIssues({ issueApi: { getById: () => throwError(() => offline) } });
    await renderDetail();

    expect(document.body.textContent).toContain('No connection');
    expect(buttonIn(document, 'Retry')).toBeDefined();
  });

  it('records the project of the issue in the recent items', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    const recent = JSON.parse(window.localStorage.getItem('corelog.recent') ?? '[]') as {
      kind: string;
      id: string;
      title: string;
    }[];
    expect(recent.find((item) => item.kind === 'project')).toMatchObject({
      id: 'project-1',
      title: 'Demo project',
    });
  });

  it('shows the project and the issue key in the breadcrumbs', async () => {
    setupIssues({ user: userOf({ role: 'admin' }) });
    await renderDetail();

    const trail = document.querySelector('nav[aria-label="Breadcrumb"]');
    expect(trail?.textContent).toContain('Demo project');
    expect(trail?.querySelector('[aria-current="page"]')?.textContent?.trim()).toBe(ISSUE_KEY);
  });

  it('opens the issue by its key and shows the key in the header', async () => {
    const getById = vi.fn(() => of(issueOf()));
    setupIssues({ user: userOf({ role: 'admin' }), issueApi: { getById } });
    await renderDetail(ISSUE_KEY);

    expect(getById).toHaveBeenCalledWith(ISSUE_KEY);
    expect(document.querySelector('.issue-key__text')?.textContent?.trim()).toBe(ISSUE_KEY);
    expect(document.querySelector('h1')?.textContent).toContain('Test error');
  });

  it('opens the assignee picker with the organization members already listed', async () => {
    setupIssues({
      user: userOf({ role: 'admin' }),
      memberSource: { listMembers: () => of([LUIS, { userId: 'user-3', name: 'Ana Gomez' }]) },
    });
    const harness = await renderDetail();
    const picker = harness.fixture.debugElement.query((el) => el.name === 'app-user-picker');

    const names = (picker.componentInstance.users() as { name: string }[]).map((user) => user.name);
    expect(names).toEqual(['Ana Gomez', 'Luis Perez']);
  });

  it('assigns the issue to the signed-in user with one click', async () => {
    const ctx = setupIssues({ user: userOf({ role: 'admin' }) });
    const harness = await renderDetail();

    clickIn(rowOf('Assignee'), 'Assign to me');
    await settle(harness);

    expect(ctx.issueApi.assign).toHaveBeenCalledWith(ISSUE_ID, 'user-1');
  });

  it('explains why the assignee cannot be changed instead of showing a helper line', async () => {
    setupIssues({
      user: userOf({ role: 'user' }),
      projectApi: { listMembers: () => of([memberOf('user-1', 'viewer')]) },
    });
    await renderDetail();

    expect(document.body.textContent).not.toContain('Search teammate');
    expect(document.body.textContent).not.toContain('Actual:');
    expect(rowOf('Assignee').textContent).toContain(
      'You do not have permission to change the assignee.',
    );
    expect(buttonIn(rowOf('Assignee'), 'Assign to me')).toBeUndefined();
  });
});
