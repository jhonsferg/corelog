import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { MessageService } from 'primeng/api';

import {
  NotificationService,
  TOAST_ERROR_LIFE_MS,
  TOAST_LIFE_MS,
  TOAST_MAX_VISIBLE,
  toastCopyOf,
} from './notification.service';

function setup() {
  TestBed.configureTestingModule({ providers: [MessageService] });
  const messages = TestBed.inject(MessageService);
  return {
    notify: TestBed.inject(NotificationService),
    add: vi.spyOn(messages, 'add'),
    clear: vi.spyOn(messages, 'clear'),
  };
}

describe('NotificationService', () => {
  afterEach(() => vi.useRealTimers());

  it('sends success toasts that close after 5 seconds', () => {
    const { notify, add } = setup();
    notify.success('Guardado');
    expect(add).toHaveBeenCalledWith({
      severity: 'success',
      summary: 'Done',
      detail: 'Guardado',
      life: TOAST_LIFE_MS,
    });
    expect(TOAST_LIFE_MS).toBe(5000);
  });

  it('keeps error toasts visible for 8 seconds', () => {
    const { notify, add } = setup();
    notify.error('Could not save');
    expect(add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'error', detail: 'Could not save.', life: 8000 }),
    );
    expect(TOAST_ERROR_LIFE_MS).toBe(8000);
  });

  it('sends info toasts with a short title', () => {
    const { notify, add } = setup();
    notify.info('Signed in');
    expect(add).toHaveBeenCalledWith(
      expect.objectContaining({ severity: 'info', summary: 'Notice', life: TOAST_LIFE_MS }),
    );
  });

  it('shows identical messages once while the first is still on screen', () => {
    const { notify, add } = setup();
    notify.error('Could not save');
    notify.error('Could not save');
    notify.success('Could not save');
    expect(add).toHaveBeenCalledTimes(2);
  });

  it('shows the same message again once the first one has expired', () => {
    vi.useFakeTimers();
    const { notify, add } = setup();
    notify.success('Guardado');
    vi.advanceTimersByTime(TOAST_LIFE_MS + 1);
    notify.success('Guardado');
    expect(add).toHaveBeenCalledTimes(2);
  });

  it('shows the same message again once the outlet released it', () => {
    const { notify, add } = setup();
    notify.success('Guardado');
    notify.released(add.mock.calls[0][0]);
    notify.success('Guardado');
    expect(add).toHaveBeenCalledTimes(2);
  });

  it('never keeps more than three toasts: the oldest is dropped', () => {
    const { notify, add, clear } = setup();
    for (const text of ['One', 'Two', 'Three']) notify.success(text);
    expect(clear).not.toHaveBeenCalled();

    notify.success('Four');
    expect(TOAST_MAX_VISIBLE).toBe(3);
    expect(clear).toHaveBeenCalledTimes(1);
    const shownAfterClear = add.mock.calls.slice(3).map(([message]) => message.detail);
    expect(shownAfterClear).toEqual(['Two', 'Three', 'Four']);
  });
});

describe('toastCopyOf', () => {
  const api = (status: number, code: string, message = 'Server message') => ({
    status,
    code,
    message,
    details: [],
  });

  it('maps forbidden, not found, network, validation and rate limit to Spanish copy', () => {
    expect(toastCopyOf(api(403, 'http.403')).summary).toBe('No permission');
    expect(toastCopyOf(api(404, 'http.404')).summary).toBe('Not found');
    expect(toastCopyOf(api(0, 'network.unreachable')).summary).toBe('No connection');
    expect(toastCopyOf(api(429, 'http.429')).summary).toBe('Too many requests');
    expect(toastCopyOf(api(422, 'issue.validation_failed')).summary).toBe('Check the data');
  });

  it('explains in Spanish that an archived project is read-only', () => {
    const copy = toastCopyOf(api(409, 'project.archived', 'the project is archived'));
    expect(copy.summary).toBe('Project archived');
    expect(copy.detail).toContain('read only');
  });

  it('knows the renamed issue error codes', () => {
    expect(toastCopyOf(api(422, 'issue.summary_required')).summary).toBe('The summary is missing');
    expect(toastCopyOf(api(422, 'issue.reporter_required')).summary).toBe(
      'The reporter is missing',
    );
    expect(toastCopyOf(api(404, 'issue.reporter_not_found')).summary).toBe('Person not found');
    expect(toastCopyOf(api(409, 'issue.key_ambiguous')).summary).toBe('Duplicate key');
    expect(toastCopyOf(api(422, 'issue.invalid_id')).summary).toBe('Invalid issue');
  });

  it('maps by error code before the status', () => {
    expect(toastCopyOf(api(400, 'project.forbidden')).summary).toBe('No permission');
  });

  it('keeps the server message of an unknown failure', () => {
    expect(toastCopyOf(api(409, 'issue.conflict', 'The issue already exists.'))).toEqual({
      summary: 'Error',
      detail: 'The issue already exists.',
    });
  });

  it('maps technical failures and keeps the server text', () => {
    expect(toastCopyOf('forbidden').summary).toBe('No permission');
    expect(toastCopyOf('Project not found').summary).toBe('Not found');
    expect(toastCopyOf('Failed to fetch').summary).toBe('No connection');
    expect(toastCopyOf('Too many requests').summary).toBe('Too many requests');
    expect(toastCopyOf('invalid label id').detail).toBe('Invalid label id.');
    expect(toastCopyOf('Could not save the team.')).toEqual({
      summary: 'Error',
      detail: 'Could not save the team.',
    });
    expect(toastCopyOf('project not found')).toEqual({
      summary: 'Not found',
      detail: 'Project not found.',
    });
    expect(toastCopyOf('You do not have permission to perform this operation.').summary).toBe(
      'No permission',
    );
  });

  it('understands raw HTTP errors and falls back for unknown values', () => {
    const offline = new HttpErrorResponse({ status: 0 });
    expect(toastCopyOf(offline).summary).toBe('No connection');
    expect(toastCopyOf(undefined, 'Something failed.')).toEqual({
      summary: 'Error',
      detail: 'Something failed.',
    });
  });
});
