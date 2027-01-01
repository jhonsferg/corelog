import { effect, inject } from '@angular/core';
import { PrimeNG } from 'primeng/config';

import { type Language, LanguageService } from '../i18n/language.service';
import { PRIMENG_TRANSLATION_EN, PRIMENG_TRANSLATION_ES } from './theme';

/**
 * Keeps the PrimeNG texts (date picker names, filter and empty messages) in the language of the
 * interface. Call it in an injection context, once, at start-up.
 */
export function followLanguageInPrimeNg(): void {
  const primeng = inject(PrimeNG);
  const languages = inject(LanguageService);
  const apply = (language: Language): void =>
    primeng.setTranslation(language === 'en' ? PRIMENG_TRANSLATION_EN : PRIMENG_TRANSLATION_ES);
  apply(languages.language());
  effect(() => apply(languages.language()));
}
