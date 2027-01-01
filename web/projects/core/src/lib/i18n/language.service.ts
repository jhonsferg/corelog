import { DOCUMENT } from '@angular/common';
import { Injectable, Signal, computed, inject, signal } from '@angular/core';

export type Language = 'es' | 'en';

export const LANGUAGE_STORAGE_KEY = 'corelog.language';

/** The texts of one screen in every language. */
export interface Messages<T> {
  readonly es: T;
  readonly en: T;
}

/**
 * Declares the texts of a screen. Spanish gives the shape, so a key that is missing or unknown in
 * English does not compile. Values may be strings or functions that build a string.
 */
export function defineMessages<T>(es: T, en: NoInfer<T>): Messages<T> {
  return { es, en };
}

/** Language of the last LanguageService in use, for helpers outside injection contexts. */
let activeLanguage: Language = 'es';

/**
 * The language in use right now, for helpers that build texts outside injection contexts (errors
 * normalized in utilities or stores). Components should prefer `injectMessages`.
 */
export function currentLanguage(): Language {
  return activeLanguage;
}

/** The language of the interface, remembered in this browser. Stored data is never translated. */
@Injectable({ providedIn: 'root' })
export class LanguageService {
  private readonly document = inject(DOCUMENT);
  private readonly current = signal<Language>(storedLanguage());
  readonly language = this.current.asReadonly();

  constructor() {
    activeLanguage = this.current();
    this.document.documentElement.lang = this.current();
  }

  set(language: Language): void {
    this.current.set(language);
    activeLanguage = language;
    this.document.documentElement.lang = language;
    try {
      localStorage.setItem(LANGUAGE_STORAGE_KEY, language);
    } catch {
      // Without storage the choice lasts until the page is reloaded.
    }
  }
}

/** The texts in the current language; call it in an injection context. */
export function injectMessages<T>(messages: Messages<T>): Signal<T> {
  const language = inject(LanguageService).language;
  return computed(() => messages[language()]);
}

/** Spanish is the default. */
function storedLanguage(): Language {
  try {
    return localStorage.getItem(LANGUAGE_STORAGE_KEY) === 'en' ? 'en' : 'es';
  } catch {
    return 'es';
  }
}
