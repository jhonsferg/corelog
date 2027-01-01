import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { type Language, LanguageService } from '@corelog/core';

export interface LanguageChoice {
  readonly language: Language;
  /** The name of the language in that language, so it can be found whatever the current one is. */
  readonly label: string;
}

/** The interface languages, in the order they are offered. */
export const LANGUAGE_CHOICES: readonly LanguageChoice[] = [
  { language: 'es', label: 'Español' },
  { language: 'en', label: 'English' },
];

/** Interface language choice: Español or English. Remembered in this browser. */
@Component({
  selector: 'app-language-switch',
  templateUrl: './language-switch.html',
  styleUrl: './language-switch.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class LanguageSwitch {
  private readonly languages = inject(LanguageService);

  protected readonly choices = LANGUAGE_CHOICES;
  protected readonly current = this.languages.language;

  protected choose(language: Language): void {
    this.languages.set(language);
  }
}
