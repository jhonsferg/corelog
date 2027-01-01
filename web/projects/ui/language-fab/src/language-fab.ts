import { ChangeDetectionStrategy, Component, inject, signal } from '@angular/core';
import { type Language, LanguageService, injectMessages } from '@corelog/core';
import { LANGUAGE_CHOICES } from '@corelog/ui/language-switch';
import { AppTooltip } from '@corelog/ui/tooltip';
import { Popover } from 'primeng/popover';

import { LANGUAGE_FAB_MESSAGES } from './language-fab.messages';

/**
 * Floating round button that opens a small menu with Español and English. The current language is marked.
 * Choosing or pressing Escape closes the menu and gives the focus back to the button. The choice is stored
 * in this browser, like the one in the signed-in user menu.
 */
@Component({
  selector: 'app-language-fab',
  imports: [AppTooltip, Popover],
  templateUrl: './language-fab.html',
  styleUrl: './language-fab.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class LanguageFab {
  private readonly languages = inject(LanguageService);

  protected readonly t = injectMessages(LANGUAGE_FAB_MESSAGES);
  protected readonly choices = LANGUAGE_CHOICES;
  protected readonly current = this.languages.language;
  protected readonly open = signal(false);

  protected onShow(): void {
    this.open.set(true);
  }

  protected onHide(): void {
    this.open.set(false);
  }

  protected choose(language: Language, panel: Popover, trigger: HTMLButtonElement): void {
    this.languages.set(language);
    this.dismiss(panel, trigger);
  }

  /** Closes the menu and returns the focus to the button that opened it. */
  protected dismiss(panel: Popover, trigger: HTMLButtonElement): void {
    panel.hide();
    trigger.focus();
  }
}
