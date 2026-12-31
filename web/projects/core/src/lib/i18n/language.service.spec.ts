import { TestBed } from '@angular/core/testing';

import {
  LANGUAGE_STORAGE_KEY,
  LanguageService,
  defineMessages,
  injectMessages,
} from './language.service';

const MESSAGES = defineMessages({ title: 'Tableros' }, { title: 'Boards' });

describe('LanguageService', () => {
  beforeEach(() => localStorage.removeItem(LANGUAGE_STORAGE_KEY));

  afterEach(() => {
    localStorage.removeItem(LANGUAGE_STORAGE_KEY);
    TestBed.resetTestingModule();
  });

  it('starts in Spanish', () => {
    expect(TestBed.inject(LanguageService).language()).toBe('es');
  });

  it('remembers the chosen language', () => {
    TestBed.inject(LanguageService).set('en');
    expect(localStorage.getItem(LANGUAGE_STORAGE_KEY)).toBe('en');
    TestBed.resetTestingModule();
    expect(TestBed.inject(LanguageService).language()).toBe('en');
  });

  it('gives the texts of the current language', () => {
    const texts = TestBed.runInInjectionContext(() => injectMessages(MESSAGES));
    expect(texts().title).toBe('Tableros');
    TestBed.inject(LanguageService).set('en');
    expect(texts().title).toBe('Boards');
  });
});
