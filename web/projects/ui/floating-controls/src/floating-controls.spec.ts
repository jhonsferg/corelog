import { TestBed } from '@angular/core/testing';

import { FloatingControls } from './floating-controls';

describe('FloatingControls', () => {
  afterEach(() => {
    TestBed.resetTestingModule();
    localStorage.clear();
  });

  it('groups the language button above the theme button', () => {
    const fixture = TestBed.createComponent(FloatingControls);
    fixture.detectChanges();
    const buttons = Array.from(fixture.nativeElement.querySelectorAll('button')) as HTMLElement[];
    expect(buttons.map((button) => button.dataset['testid'])).toEqual([
      'language-toggle',
      'theme-toggle',
    ]);
  });
});
