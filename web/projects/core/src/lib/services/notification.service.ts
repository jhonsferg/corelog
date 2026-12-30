import { HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { MessageService, ToastMessageOptions } from 'primeng/api';

import { ApiError } from '../models';
import { asApiError, isApiError } from '../utils/api-error';

/** Auto-close times. Errors stay longer because they need to be read and acted on. */
export const TOAST_LIFE_MS = 5000;
export const TOAST_ERROR_LIFE_MS = 8000;
/** Toasts on screen at once. When a new one arrives the oldest is dropped. */
export const TOAST_MAX_VISIBLE = 3;

interface ToastCopy {
  readonly summary: string;
  readonly detail: string;
}

const FORBIDDEN: ToastCopy = {
  summary: 'No permission',
  detail:
    'You do not have permission to do this. Ask whoever administers the workspace for access.',
};
const NOT_FOUND: ToastCopy = {
  summary: 'Not found',
  detail: 'We could not find what you are looking for. It may have been moved or deleted.',
};
const NETWORK: ToastCopy = {
  summary: 'No connection',
  detail: 'Could not connect to the server. Check your connection and try again.',
};
const VALIDATION: ToastCopy = {
  summary: 'Check the data',
  detail: 'Some data is not valid. Review it and try again.',
};
const ARCHIVED: ToastCopy = {
  summary: 'Project archived',
  detail: 'This project is archived and read only. Restore it to make changes.',
};
const RATE_LIMIT: ToastCopy = {
  summary: 'Too many requests',
  detail: 'You made too many requests in a row. Wait a moment and try again.',
};

/** Wording of the failures whose raw text means nothing to a person, mapped to a readable copy. */
const TECHNICAL_PATTERNS: readonly (readonly [RegExp, ToastCopy])[] = [
  [/network|failed to fetch|unreachable|offline/i, NETWORK],
  [/too many requests|rate.?limit|throttl/i, RATE_LIMIT],
];

/** Copy of the issue failures that deserve their own sentence. */
const ISSUE_CODE_COPY: Readonly<Record<string, ToastCopy>> = {
  'issue.summary_required': {
    summary: 'The summary is missing',
    detail: 'Write a summary for the issue.',
  },
  'issue.reporter_required': {
    summary: 'The reporter is missing',
    detail: 'Indicate who reports the issue.',
  },
  'issue.reporter_not_found': {
    summary: 'Person not found',
    detail: 'We could not find the person reporting the issue.',
  },
  'issue.key_ambiguous': {
    summary: 'Duplicate key',
    detail:
      'That key exists in several organizations. Open the issue from the corresponding organization.',
  },
  'issue.invalid_id': {
    summary: 'Invalid issue',
    detail: 'The identifier is not a valid issue key or code.',
  },
};

/** Copy of the personal note failures. */
const NOTE_CODE_COPY: Readonly<Record<string, ToastCopy>> = {
  'note.not_found': {
    summary: 'Note not found',
    detail: 'The note no longer exists. You may have deleted it in another tab.',
  },
  'note.link_forbidden': {
    summary: 'Cannot link',
    detail: 'We could not find that issue or you do not have access to it.',
  },
  'note.invalid': {
    summary: 'Check the note',
    detail:
      'At most 120 characters in the title, 10 labels of 30 characters and 20,000 in the text.',
  },
};

function copyForStatus(status: number): ToastCopy | null {
  if (status === 0) return NETWORK;
  if (status === 403) return FORBIDDEN;
  if (status === 404) return NOT_FOUND;
  if (status === 429) return RATE_LIMIT;
  return null;
}

function copyForCode(code: string): ToastCopy | null {
  if (code === 'project.archived') return ARCHIVED;
  const issueCopy = ISSUE_CODE_COPY[code] ?? NOTE_CODE_COPY[code];
  if (issueCopy) return issueCopy;
  if (/forbidden|permission|not_allowed/i.test(code)) return FORBIDDEN;
  if (/not_found/i.test(code)) return NOT_FOUND;
  if (/^network\./i.test(code)) return NETWORK;
  if (/rate_limit|too_many/i.test(code)) return RATE_LIMIT;
  if (/validation|invalid/i.test(code)) return VALIDATION;
  return null;
}

/**
 * The single place that turns an error (an ApiError, an HTTP error, or the text of one) into the copy of
 * an error toast. Known failures get a short title and a sentence; technical failures get their own copy
 * and other server messages are shown as they are.
 */
export function toastCopyOf(
  source: unknown,
  fallback = 'An unexpected error occurred.',
): ToastCopy {
  if (typeof source === 'string') return copyForText(source, fallback);
  if (isApiError(source) || source instanceof HttpErrorResponse) {
    const error: ApiError = asApiError(source);
    const known = copyForCode(error.code) ?? copyForStatus(error.status);
    if (known) return known;
    return { summary: 'Error', detail: error.message ? asSentence(error.message) : fallback };
  }
  if (source instanceof Error && source.message) return copyForText(source.message, fallback);
  return { summary: 'Error', detail: fallback };
}

/** Short title for a server message that already reads well: the text itself says what failed. */
function summaryOf(message: string): string {
  if (/forbidden|permission|not allowed/i.test(message)) return FORBIDDEN.summary;
  if (/not found|does not exist|no such/i.test(message)) return NOT_FOUND.summary;
  return 'Error';
}

/** A server message that starts in lower case or has no final stop reads as a sentence. */
function asSentence(message: string): string {
  const capitalized = message.charAt(0).toLocaleUpperCase('en') + message.slice(1);
  return /[.!?…]$/.test(capitalized) ? capitalized : capitalized + '.';
}

function copyForText(text: string, fallback: string): ToastCopy {
  const message = text.trim();
  if (!message) return { summary: 'Error', detail: fallback };
  const match = TECHNICAL_PATTERNS.find(([pattern]) => pattern.test(message));
  return match ? match[1] : { summary: summaryOf(message), detail: asSentence(message) };
}

interface ShownToast {
  readonly signature: string;
  readonly message: ToastMessageOptions;
  readonly expiresAt: number;
}

/**
 * Short feedback toasts. The toast outlet (`<app-toast-host>`) is rendered by the app root.
 * Identical messages that are still on screen are shown once, at most TOAST_MAX_VISIBLE are visible
 * (the oldest goes first), and errors are translated through `toastCopyOf`.
 */
@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly messages = inject(MessageService);
  private shown: ShownToast[] = [];

  success(detail: string): void {
    this.show({ severity: 'success', summary: 'Done', detail, life: TOAST_LIFE_MS });
  }

  info(detail: string): void {
    this.show({ severity: 'info', summary: 'Notice', detail, life: TOAST_LIFE_MS });
  }

  /** Accepts the message text or the error itself; both go through the same mapper. */
  error(source: unknown): void {
    const { summary, detail } = toastCopyOf(source);
    this.show({ severity: 'error', summary, detail, life: TOAST_ERROR_LIFE_MS });
  }

  /** Called by the toast outlet when a toast leaves the screen, so its slot is free again. */
  released(message: ToastMessageOptions): void {
    const signature = `${message.severity}|${message.summary}|${message.detail}`;
    this.shown = this.shown.filter(
      (entry) => entry.message !== message && entry.signature !== signature,
    );
  }

  private show(message: ToastMessageOptions): void {
    const now = Date.now();
    this.shown = this.shown.filter((entry) => entry.expiresAt > now);

    const signature = `${message.severity}|${message.summary}|${message.detail}`;
    if (this.shown.some((entry) => entry.signature === signature)) return;

    if (this.shown.length >= TOAST_MAX_VISIBLE) {
      // PrimeNG cannot remove one toast: clear the stack and show again the ones that stay.
      const keep = this.shown.slice(this.shown.length - (TOAST_MAX_VISIBLE - 1));
      this.messages.clear();
      this.shown = [];
      keep.forEach((entry) => this.push(entry.signature, entry.message, entry.expiresAt - now));
    }
    this.push(signature, message, message.life ?? TOAST_LIFE_MS);
  }

  private push(signature: string, message: ToastMessageOptions, life: number): void {
    const toast: ToastMessageOptions = { ...message, life: Math.max(life, TOAST_LIFE_MS / 5) };
    this.shown.push({ signature, message: toast, expiresAt: Date.now() + (toast.life ?? 0) });
    this.messages.add(toast);
  }
}
