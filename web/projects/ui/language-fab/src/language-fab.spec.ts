import { TestBed } from '@angular/core/testing';
import { LANGUAGE_STORAGE_KEY, LanguageService } from '@corelog/core';

import { LanguageFab } from './language-fab';

function setup(stored?: string) {
  localStorage.clear();
  if (stored) localStorage.setItem(LANGUAGE_STORAGE_KEY, stored);
  const fixture = TestBed.createComponent(LanguageFab);
  fixture.detectChanges();
  const button = fixture.nativeElement.querySelector('button') as HTMLButtonElement;
  return { fixture, button, languages: TestBed.inject(LanguageService) };
}

function option(code: string): HTMLButtonElement | null {
  const selector = `[data-testid="language-option"][lang="${code}"]`;
  return document.querySelector<HTMLButtonElement>(selector);
}

describe('LanguageFab', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
    localStorage.clear();
  });

  it('names the action in the interface language and marks the menu as a popup', () => {
    const { button } = setup('es');
    expect(button.getAttribute('data-testid')).toBe('language-toggle');
    expect(button.getAttribute('aria-label')).toBe('Cambiar idioma');
    expect(button.getAttribute('aria-haspopup')).toBe('true');
    expect(button.getAttribute('aria-expanded')).toBe('false');
    expect(button.querySelector('.pi-globe')).not.toBeNull();
  });

  it('offers both languages and marks the current one', () => {
    const { fixture, button } = setup('es');
    button.click();
    fixture.detectChanges();
    expect(button.getAttribute('aria-expanded')).toBe('true');
    expect(option('es')?.getAttribute('aria-current')).toBe('true');
    expect(option('en')?.getAttribute('aria-current')).toBeNull();
  });

  it('switches the language from the menu and renames the action in it', () => {
    const { fixture, button, languages } = setup('es');
    button.click();
    fixture.detectChanges();
    option('en')?.click();
    fixture.detectChanges();
    expect(languages.language()).toBe('en');
    expect(localStorage.getItem(LANGUAGE_STORAGE_KEY)).toBe('en');
    expect(button.getAttribute('aria-label')).toBe('Change language');
  });

  it('gives the focus back to the button when Escape closes the menu', () => {
    const { fixture, button } = setup('es');
    button.click();
    fixture.detectChanges();
    const menu = document.querySelector<HTMLElement>('[data-testid="language-menu"]');
    menu?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    expect(document.activeElement).toBe(button);
  });
});
