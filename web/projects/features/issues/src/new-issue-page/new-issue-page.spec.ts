import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { Router, Routes } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import { NotificationService, UNSAVED_CHANGES_PROMPT, unsavedChangesGuard } from '@corelog/core';
import { guardConsole, installViewport } from '@corelog/core/testing';
import { Observable, throwError, of } from 'rxjs';
import { type Mock, afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { projectOf, setupIssues, issueOf } from '../testing/issue-test-kit';
import { NewIssuePage } from './new-issue-page';

@Component({ selector: 'app-list-stub', template: '<p>Issue list</p>' })
class ListStub {}

@Component({ selector: 'app-detail-stub', template: '<p>Issue detail</p>' })
class DetailStub {}

const ROUTES: Routes = [
  { path: 'issues/new', component: NewIssuePage, canDeactivate: [unsavedChangesGuard] },
  { path: 'browse/:issueKey', component: DetailStub },
  { path: 'issues', component: ListStub },
];

function setField(selector: string, value: string): void {
  const element = document.querySelector<HTMLInputElement | HTMLTextAreaElement>(selector);
  if (!element) throw new Error(`no field ${selector}`);
  element.value = value;
  element.dispatchEvent(new Event('input'));
  element.dispatchEvent(new Event('blur'));
}

function fillSummary(value: string): void {
  setField('input[formcontrolname="summary"]', value);
}

function fillDescription(value: string): void {
  setField('textarea[aria-label="Description"]', value);
}

function buttonByText(text: string): HTMLButtonElement | undefined {
  return Array.from(document.querySelectorAll('button')).find(
    (button) => button.textContent?.trim() === text,
  );
}

function clickButton(text: string): void {
  const button = buttonByText(text);
  if (!button) throw new Error(`no button named ${text}`);
  button.click();
}

function headingNamed(text: string): HTMLElement | undefined {
  return Array.from(document.querySelectorAll<HTMLElement>('h1, h2, h3')).find(
    (heading) => heading.textContent?.trim() === text,
  );
}

async function renderPage(): Promise<RouterTestingHarness> {
  const harness = await RouterTestingHarness.create('/issues/new');
  harness.fixture.detectChanges();
  await harness.fixture.whenStable();
  harness.fixture.detectChanges();
  return harness;
}

describe('NewIssuePage', () => {
  const guard = guardConsole();
  let restoreViewport: () => void;
  let prompt: Mock<(copy: { title: string }) => Promise<boolean>>;

  beforeEach(() => {
    window.localStorage.clear();
    restoreViewport = installViewport(1280);
    prompt = vi.fn((_copy: { title: string }) => Promise.resolve(false));
  });

  afterEach(() => {
    restoreViewport();
  });

  function setup(
    create: () => Observable<unknown> = () => of(issueOf({ id: 'issue-9', key: 'CORE-9' })),
  ) {
    const issueSetup = setupIssues({ issueApi: { create } });
    TestBed.configureTestingModule({
      providers: [{ provide: UNSAVED_CHANGES_PROMPT, useValue: prompt }],
    });
    TestBed.inject(Router).resetConfig(ROUTES);
    return issueSetup;
  }

  it('groups the form in sections with labelled fields', async () => {
    setup();
    await renderPage();

    expect(headingNamed('New issue')).toBeDefined();
    expect(headingNamed('Main details')).toBeDefined();
    expect(headingNamed('Classification')).toBeDefined();
    expect(document.querySelector('textarea[aria-label="Description"]')).not.toBeNull();
    expect(document.querySelector('input[formcontrolname="summary"]')).not.toBeNull();
    expect(buttonByText('Create issue')).toBeDefined();
    // Two columns on desktop: the main fields and the classification side column.
    expect(document.querySelector('aside[aria-label="Classification"]')).not.toBeNull();
    guard.expectNoConsoleOutput();
  });

  it('shows validation messages on submit without calling the server', async () => {
    const setupResult = setup();
    const harness = await renderPage();

    clickButton('Create issue');
    harness.fixture.detectChanges();

    expect(document.body.textContent).toContain('Write a summary.');
    expect(document.body.textContent).toContain('Describe the issue.');
    expect(setupResult.issueApi.create).not.toHaveBeenCalled();
  });

  it('shows no error on untouched empty fields', async () => {
    setup();
    await renderPage();

    expect(document.querySelector('.field-row__text--error')).toBeNull();
    expect(document.querySelector('[aria-invalid="true"]')).toBeNull();
  });

  it('creates the issue in the preselected project and remembers it', async () => {
    const setupResult = setup();
    const harness = await renderPage();
    fillSummary('Blank screen');
    fillDescription('When opening the panel');
    harness.fixture.detectChanges();

    clickButton('Create issue');
    await harness.fixture.whenStable();

    expect(setupResult.issueApi.create).toHaveBeenCalledWith(
      expect.objectContaining({ projectId: 'project-1' }),
    );
    expect(window.localStorage.getItem('corelog.create-issue.project')).toBe('project-1');
  });

  it('preselects the project used last time', async () => {
    window.localStorage.setItem('corelog.create-issue.project', 'project-2');
    const setupResult = setup();
    setupResult.projectApi['list'].mockReturnValue(
      of([projectOf(), projectOf({ id: 'project-2', name: 'Other', key: 'OTR' })]),
    );
    await renderPage();

    expect(document.body.textContent).toContain('Other (OTR)');
  });

  it('leaves the page without a prompt when nothing was typed', async () => {
    setup();
    const harness = await renderPage();

    clickButton('Cancel');
    await harness.fixture.whenStable();

    expect(TestBed.inject(Router).url).toBe('/issues');
    expect(prompt).not.toHaveBeenCalled();
  });

  it('asks before leaving with typed values and stays when the user keeps editing', async () => {
    setup();
    const harness = await renderPage();
    fillSummary('Blank screen');
    harness.fixture.detectChanges();

    clickButton('Cancel');
    await harness.fixture.whenStable();

    expect(prompt).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'You have unsaved changes' }),
    );
    expect(TestBed.inject(Router).url).toBe('/issues/new');
    expect(
      document.querySelector<HTMLInputElement>('input[formcontrolname="summary"]')?.value,
    ).toBe('Blank screen');
  });

  it('leaves after confirming the discard dialog', async () => {
    setup();
    prompt.mockResolvedValue(true);
    const harness = await renderPage();
    fillSummary('Blank screen');
    harness.fixture.detectChanges();

    clickButton('Cancel');
    await harness.fixture.whenStable();

    expect(TestBed.inject(Router).url).toBe('/issues');
  });

  it('redirects to the new issue after a successful create without showing the prompt', async () => {
    const setupResult = setup();
    const harness = await renderPage();
    fillSummary('Blank screen');
    fillDescription('When opening the panel');
    harness.fixture.detectChanges();

    clickButton('Create issue');
    await harness.fixture.whenStable();

    expect(TestBed.inject(Router).url).toBe('/browse/CORE-9');
    expect(prompt).not.toHaveBeenCalled();
    expect(setupResult.issueApi.create).toHaveBeenCalledWith(
      expect.objectContaining({ summary: 'Blank screen' }),
    );
  });

  it('stays on the form with the typed values when the server refuses the issue', async () => {
    setup(() => throwError(() => new Error('The project is archived')));
    const notify = vi.spyOn(TestBed.inject(NotificationService), 'error');
    const harness = await renderPage();
    fillSummary('Blank screen');
    fillDescription('When opening the panel');
    harness.fixture.detectChanges();

    clickButton('Create issue');
    await harness.fixture.whenStable();

    expect(notify).toHaveBeenCalledWith('The project is archived');
    expect(TestBed.inject(Router).url).toBe('/issues/new');
    expect(
      document.querySelector<HTMLInputElement>('input[formcontrolname="summary"]')?.value,
    ).toBe('Blank screen');
  });

  it('renders without console warnings or errors', async () => {
    setup();
    await renderPage();
    guard.expectNoConsoleOutput();
  });
});
