import { HttpErrorResponse } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { MessageService, ToastMessageOptions } from 'primeng/api';

import { ApiError } from '../models';
import { currentLanguage, defineMessages } from '../i18n/language.service';
import { asApiError, isApiError } from '../utils/api-error';

/** Auto-close times. Errors stay longer because they need to be read and acted on. */
export const TOAST_LIFE_MS = 5000;
export const TOAST_ERROR_LIFE_MS = 8000;
/** Toasts on screen at once. When a new one arrives the oldest is dropped. */
export const TOAST_MAX_VISIBLE = 3;

export interface ToastCopy {
  readonly summary: string;
  readonly detail: string;
}

/** Every text of the toasts. Spanish gives the shape. */
export interface ToastTexts {
  readonly success: string;
  readonly info: string;
  readonly error: string;
  readonly generic: string;
  readonly forbidden: ToastCopy;
  readonly notFound: ToastCopy;
  readonly network: ToastCopy;
  readonly validation: ToastCopy;
  readonly archived: ToastCopy;
  readonly rateLimit: ToastCopy;
  /** Copy of the issue failures that deserve their own sentence, by API code. */
  readonly issueCodes: Readonly<Record<string, ToastCopy>>;
  /** Copy of the personal note failures, by API code. */
  readonly noteCodes: Readonly<Record<string, ToastCopy>>;
}

export const TOAST_MESSAGES = defineMessages<ToastTexts>(
  {
    success: 'Listo',
    info: 'Aviso',
    error: 'Error',
    generic: 'Ocurrió un error inesperado.',
    forbidden: {
      summary: 'Sin permiso',
      detail: 'No tienes permiso para hacer esto. Pide acceso a quien administra el espacio.',
    },
    notFound: {
      summary: 'No encontrado',
      detail: 'No encontramos lo que buscas. Puede que se haya movido o eliminado.',
    },
    network: {
      summary: 'Sin conexión',
      detail: 'No se pudo conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.',
    },
    validation: {
      summary: 'Revisa los datos',
      detail: 'Algunos datos no son válidos. Revísalos e inténtalo de nuevo.',
    },
    archived: {
      summary: 'Proyecto archivado',
      detail: 'Este proyecto está archivado y es de solo lectura. Restáuralo para hacer cambios.',
    },
    rateLimit: {
      summary: 'Demasiadas solicitudes',
      detail: 'Hiciste demasiadas solicitudes seguidas. Espera un momento e inténtalo de nuevo.',
    },
    issueCodes: {
      'issue.summary_required': {
        summary: 'Falta el resumen',
        detail: 'Escribe un resumen para la incidencia.',
      },
      'issue.reporter_required': {
        summary: 'Falta quien reporta',
        detail: 'Indica quién reporta la incidencia.',
      },
      'issue.reporter_not_found': {
        summary: 'Persona no encontrada',
        detail: 'No encontramos a la persona que reporta la incidencia.',
      },
      'issue.key_ambiguous': {
        summary: 'Clave repetida',
        detail:
          'Esa clave existe en varias organizaciones. Abre la incidencia desde la organización que corresponde.',
      },
      'issue.invalid_id': {
        summary: 'Incidencia no válida',
        detail: 'El identificador no es una clave ni un código de incidencia válido.',
      },
    },
    noteCodes: {
      'note.not_found': {
        summary: 'Nota no encontrada',
        detail: 'La nota ya no existe. Puede que la hayas eliminado en otra pestaña.',
      },
      'note.link_forbidden': {
        summary: 'No se puede vincular',
        detail: 'No encontramos esa incidencia o no tienes acceso a ella.',
      },
      'note.invalid': {
        summary: 'Revisa la nota',
        detail:
          'Máximo 120 caracteres en el título, 10 etiquetas de 30 caracteres y 20 000 en el texto.',
      },
    },
  },
  {
    success: 'Done',
    info: 'Notice',
    error: 'Error',
    generic: 'An unexpected error occurred.',
    forbidden: {
      summary: 'No permission',
      detail:
        'You do not have permission to do this. Ask whoever manages the workspace for access.',
    },
    notFound: {
      summary: 'Not found',
      detail: 'We could not find what you are looking for. It may have been moved or deleted.',
    },
    network: {
      summary: 'No connection',
      detail: 'Could not connect to the server. Check your connection and try again.',
    },
    validation: {
      summary: 'Check the data',
      detail: 'Some data is not valid. Check it and try again.',
    },
    archived: {
      summary: 'Archived project',
      detail: 'This project is archived and read-only. Restore it to make changes.',
    },
    rateLimit: {
      summary: 'Too many requests',
      detail: 'You made too many requests in a row. Wait a moment and try again.',
    },
    issueCodes: {
      'issue.summary_required': {
        summary: 'Summary missing',
        detail: 'Write a summary for the issue.',
      },
      'issue.reporter_required': {
        summary: 'Reporter missing',
        detail: 'Choose who reports the issue.',
      },
      'issue.reporter_not_found': {
        summary: 'Person not found',
        detail: 'We could not find the person who reports the issue.',
      },
      'issue.key_ambiguous': {
        summary: 'Key repeated',
        detail:
          'That key exists in several organizations. Open the issue from the organization it belongs to.',
      },
      'issue.invalid_id': {
        summary: 'Invalid issue',
        detail: 'The identifier is neither a key nor a valid issue code.',
      },
    },
    noteCodes: {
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
          'Maximum 120 characters in the title, 10 tags of 30 characters and 20,000 in the text.',
      },
    },
  },
);

/** Words that only appear in Spanish text: a message with one of them is shown as it is. */
const SPANISH_HINT =
  /[áéíóúñ¿¡]|\b(el|la|los|las|de|del|no|se|un|una|que|por|para|con|tu|tus|puede)\b/i;

/** English wording of the common API failures, mapped to the copy of the texts given. */
function englishPatternsOf(texts: ToastTexts): readonly (readonly [RegExp, ToastCopy])[] {
  return [
    [/forbidden|permission|not allowed|unauthori[sz]ed access/i, texts.forbidden],
    [/not found|does not exist|no such/i, texts.notFound],
    [/network|failed to fetch|unreachable|timed? ?out|offline/i, texts.network],
    [/too many requests|rate.?limit|throttl/i, texts.rateLimit],
    [/invalid|validation|required|must be|malformed/i, texts.validation],
  ];
}

function copyForStatus(status: number, texts: ToastTexts): ToastCopy | null {
  if (status === 0) return texts.network;
  if (status === 403) return texts.forbidden;
  if (status === 404) return texts.notFound;
  if (status === 429) return texts.rateLimit;
  return null;
}

function copyForCode(code: string, texts: ToastTexts): ToastCopy | null {
  if (code === 'project.archived') return texts.archived;
  const issueCopy = texts.issueCodes[code] ?? texts.noteCodes[code];
  if (issueCopy) return issueCopy;
  if (/forbidden|permission|not_allowed/i.test(code)) return texts.forbidden;
  if (/not_found/i.test(code)) return texts.notFound;
  if (/^network\./i.test(code)) return texts.network;
  if (/rate_limit|too_many/i.test(code)) return texts.rateLimit;
  if (/validation|invalid/i.test(code)) return texts.validation;
  return null;
}

/**
 * The single place that turns an error (an ApiError, an HTTP error, or the text of one) into the
 * copy of an error toast. Known failures get a short title and a sentence in the texts given (Spanish by
 * default); English text from the server is translated when it matches a common failure; server
 * messages in Spanish are kept as they are.
 */
export function toastCopyOf(
  source: unknown,
  fallback?: string,
  texts: ToastTexts = TOAST_MESSAGES.es,
): ToastCopy {
  const generic = fallback ?? texts.generic;
  if (typeof source === 'string') return copyForText(source, generic, texts);
  if (isApiError(source) || source instanceof HttpErrorResponse) {
    const error: ApiError = asApiError(source);
    const known = copyForCode(error.code, texts) ?? copyForStatus(error.status, texts);
    if (known) return known;
    return {
      summary: texts.error,
      detail: error.message ? asSentence(error.message) : generic,
    };
  }
  if (source instanceof Error && source.message) return copyForText(source.message, generic, texts);
  return { summary: texts.error, detail: generic };
}

/** Short title for a Spanish message that already reads well: the text itself says what failed. */
function summaryOfSpanish(message: string, texts: ToastTexts): string {
  if (/permiso/i.test(message)) return texts.forbidden.summary;
  if (/no existe|no se encontr|no encontrad/i.test(message)) return texts.notFound.summary;
  if (/conectar con el servidor|conexión/i.test(message)) return texts.network.summary;
  if (/demasiadas solicitudes|demasiadas peticiones/i.test(message)) {
    return texts.rateLimit.summary;
  }
  return texts.error;
}

/** A server message that starts in lower case or has no final stop reads as a sentence. */
function asSentence(message: string): string {
  const capitalized = message.charAt(0).toLocaleUpperCase('es') + message.slice(1);
  return /[.!?…]$/.test(capitalized) ? capitalized : capitalized + '.';
}

function copyForText(text: string, fallback: string, texts: ToastTexts): ToastCopy {
  const message = text.trim();
  if (!message) return { summary: texts.error, detail: fallback };
  if (SPANISH_HINT.test(message)) {
    return { summary: summaryOfSpanish(message, texts), detail: asSentence(message) };
  }
  const match = englishPatternsOf(texts).find(([pattern]) => pattern.test(message));
  return match ? match[1] : { summary: texts.error, detail: message };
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
    const texts = TOAST_MESSAGES[currentLanguage()];
    this.show({ severity: 'success', summary: texts.success, detail, life: TOAST_LIFE_MS });
  }

  info(detail: string): void {
    const texts = TOAST_MESSAGES[currentLanguage()];
    this.show({ severity: 'info', summary: texts.info, detail, life: TOAST_LIFE_MS });
  }

  /** Accepts the message text or the error itself; both go through the same mapper. */
  error(source: unknown): void {
    const texts = TOAST_MESSAGES[currentLanguage()];
    const { summary, detail } = toastCopyOf(source, undefined, texts);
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
