import { TestBed } from '@angular/core/testing';

import { NOTES_ROUTES } from './notes.routes';

describe('NOTES_ROUTES', () => {
  it('serves the notes page at the mount point with a title in the interface language', () => {
    expect(NOTES_ROUTES.map((route) => route.path)).toEqual(['']);
    const title = NOTES_ROUTES[0]?.title as () => string;
    expect(TestBed.runInInjectionContext(title)).toBe('Mis apuntes');
  });

  it('lazy-loads the page component', async () => {
    const component = await NOTES_ROUTES[0]?.loadComponent?.();
    expect(component).toBeDefined();
  });
});
