import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, convertToParamMap } from '@angular/router';
import {
  ApiError,
  AuthStore,
  LOCATION_ASSIGN,
  Organization,
  OrganizationApiService,
} from '@corelog/core';
import { Observable, of, throwError } from 'rxjs';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { createdOf, orgOf, setupOrgContext } from '../testing/org-test-kit';
import { OnboardingPage } from './onboarding-page';

type Overrides = Partial<
  Record<keyof OrganizationApiService, (...args: never[]) => Observable<unknown>>
>;

function newOrg(id: string, name: string): Organization {
  return orgOf('owner', { id, name, slug: 'acme-corp' });
}

function create(path: { new?: boolean } = {}, overrides: Overrides = {}) {
  const query = path.new ? { new: '1' } : {};
  const assign = vi.fn();
  const context = setupOrgContext('owner', overrides, [
    {
      provide: ActivatedRoute,
      useValue: { snapshot: { queryParamMap: convertToParamMap(query) } },
    },
    { provide: LOCATION_ASSIGN, useValue: assign },
  ]);
  const router = TestBed.inject(Router);
  const navigate = vi.spyOn(router, 'navigateByUrl').mockResolvedValue(true);
  const fixture: ComponentFixture<OnboardingPage> = TestBed.createComponent(OnboardingPage);
  fixture.detectChanges();
  return { ...context, fixture, navigate, assign };
}

function input(label: string): HTMLInputElement {
  const el = document.querySelector(`input[aria-label="${label}"]`);
  if (!el) throw new Error(`no input ${label}`);
  return el as HTMLInputElement;
}

function typeInto(el: HTMLInputElement, value: string, fixture: ComponentFixture<unknown>): void {
  el.value = value;
  el.dispatchEvent(new Event('input'));
  fixture.detectChanges();
}

function buttonNamed(name: string): HTMLButtonElement | undefined {
  return Array.from(document.querySelectorAll('button')).find(
    (b) => b.textContent?.trim() === name,
  );
}

function heading(name: string): HTMLElement | undefined {
  return Array.from(document.querySelectorAll<HTMLElement>('h2, h3')).find(
    (h) => h.textContent?.trim().startsWith(name) ?? false,
  );
}

/** Fills the organization form (name derives the slug) and submits it. */
function fillOrgForm(fixture: ComponentFixture<unknown>, name = 'Acme Corp'): void {
  typeInto(input('Organization name'), name, fixture);
  buttonNamed('Create organization')?.click();
  fixture.detectChanges();
}

describe('OnboardingPage', () => {
  afterEach(() => {
    vi.restoreAllMocks();
    localStorage.clear();
  });

  it('starts at the choice step with create and join options', () => {
    create();
    expect(buttonNamed('Create organization')).toBeDefined();
    expect(input('Invitation link or code')).toBeDefined();
  });

  it('shows the photograph of the current step beside it', () => {
    const first = create();
    const art = (): Element | null => document.querySelector('.onboarding__art-image');
    expect(art()?.getAttribute('src')).toBe('/images/onboarding/onboarding-create-org.webp');
    expect(art()?.getAttribute('alt')).toBe('');
    first.fixture.destroy();
  });

  it('starts at the organization step with ?new=1', () => {
    create({ new: true });
    expect(heading('Organization details')).toBeDefined();
    expect(document.querySelector('input[aria-label="Invitation link or code"]')).toBeNull();
  });

  it('derives the slug from the name and keeps it editable', () => {
    const { fixture } = create({ new: true });
    typeInto(input('Organization name'), 'Acme Corp', fixture);
    expect(input('Organization identifier').value).toBe('acme-corp');
    typeInto(input('Organization identifier'), 'mi-org', fixture);
    typeInto(input('Organization name'), 'Another', fixture);
    expect(input('Organization identifier').value).toBe('mi-org');
  });

  it('does not submit an invalid slug', () => {
    const { api, fixture } = create({ new: true });
    typeInto(input('Organization name'), 'Acme', fixture);
    typeInto(input('Organization identifier'), 'a', fixture);
    buttonNamed('Create organization')?.click();
    fixture.detectChanges();
    expect(api.create).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('Use 3 to 40 characters');
  });

  it('shows the server message when the slug is taken and stays on the form', () => {
    const taken: ApiError = { status: 409, code: 'org.slug_taken', message: 'taken', details: [] };
    const { fixture } = create({ new: true }, { create: () => throwError(() => taken) });
    fillOrgForm(fixture);
    expect(document.body.textContent).toContain(
      'That identifier is already in use. Choose another.',
    );
    expect(heading('Organization details')).toBeDefined();
  });

  it('shows the limit message when the user already owns five organizations', () => {
    const limit: ApiError = {
      status: 409,
      code: 'org.limit_reached',
      message: 'limit',
      details: [],
    };
    const { fixture } = create({ new: true }, { create: () => throwError(() => limit) });
    fillOrgForm(fixture);
    expect(document.body.textContent).toContain(
      'You reached the maximum of organizations you can create (5).',
    );
  });

  it('creates the organization, makes it current and moves to the invite step', () => {
    const { api, store, fixture } = create(
      { new: true },
      { create: () => of(newOrg('o-new', 'Acme Corp')) },
    );
    fillOrgForm(fixture);
    expect(heading('Invite your team')).toBeDefined();
    expect(api.create).toHaveBeenCalledWith({ name: 'Acme Corp', slug: 'acme-corp' });
    expect(store.currentOrgId()).toBe('o-new');
  });

  it('validates invitation emails and sends the valid ones', () => {
    const { api, fixture } = create(
      { new: true },
      {
        create: () => of(newOrg('o-new', 'Acme Corp')),
        createInvitations: () => of([createdOf('i1', 'ana@example.com')]),
      },
    );
    fillOrgForm(fixture);

    typeInto(input('Email of guest 1'), 'not-an-email', fixture);
    buttonNamed('Create invitations')?.click();
    fixture.detectChanges();
    expect(document.body.textContent).toContain('Enter a valid email');
    expect(api.createInvitations).not.toHaveBeenCalled();

    typeInto(input('Email of guest 1'), 'ana@example.com', fixture);
    buttonNamed('Create invitations')?.click();
    fixture.detectChanges();
    expect(document.querySelector('[aria-label="Copy link of ana@example.com"]')).not.toBeNull();
    expect(api.createInvitations).toHaveBeenCalledWith('o-new', [
      { email: 'ana@example.com', role: 'member' },
    ]);
  });

  it('lets the user skip the invite step and finish in the projects page', () => {
    const { fixture, assign } = create(
      { new: true },
      { create: () => of(newOrg('o-new', 'Acme Corp')) },
    );
    fillOrgForm(fixture);
    buttonNamed('Skip this step')?.click();
    fixture.detectChanges();
    expect(heading('All set')).toBeDefined();

    buttonNamed('Go to projects')?.click();
    expect(assign).toHaveBeenCalledWith('/workspace/projects');
  });

  it('takes a pasted invitation link to the accept page', () => {
    const { fixture, navigate } = create();
    typeInto(
      input('Invitation link or code'),
      'http://localhost:5173/invite/tok-abcdefghijklmnop',
      fixture,
    );
    buttonNamed('Continue')?.click();
    expect(navigate).toHaveBeenCalledWith('/invite/tok-abcdefghijklmnop');
  });

  it('rejects text that is not an invitation link', () => {
    const { fixture, navigate } = create();
    typeInto(input('Invitation link or code'), 'hola', fixture);
    buttonNamed('Continue')?.click();
    fixture.detectChanges();
    expect(document.body.textContent).toContain('Enter a valid invitation link.');
    expect(navigate).not.toHaveBeenCalled();
  });

  it('labels the steps in Spanish, highlights the current one and marks the team step optional', () => {
    create({ new: true });
    const steps = Array.from(document.querySelectorAll('.onboarding__step'));
    expect(steps.map((s) => s.querySelector('.onboarding__step-title')?.textContent)).toEqual([
      expect.stringContaining('Choose'),
      expect.stringContaining('Organization'),
      expect.stringContaining('Team'),
      expect.stringContaining('Finish'),
    ]);
    expect(steps[1].getAttribute('aria-current')).toBe('step');
    expect(steps[2].textContent).toContain('Optional');
  });

  it('always offers to sign out and returns to the login page', () => {
    const { fixture, navigate } = create();
    const logout = vi.fn();
    (TestBed.inject(AuthStore) as unknown as { logout: () => void }).logout = logout;
    buttonNamed('Sign out')?.click();
    fixture.detectChanges();
    expect(logout).toHaveBeenCalled();
    expect(navigate).toHaveBeenCalledWith('/login', { replaceUrl: true });
  });

  it('lets a user who opened the wizard from the switcher cancel back to the workspace', () => {
    const { assign } = create({ new: true });
    buttonNamed('Cancel')?.click();
    expect(assign).toHaveBeenCalledWith('/workspace/');
  });

  it('shows no cancel action when the wizard is the first thing the user sees', () => {
    create();
    expect(buttonNamed('Cancel')).toBeUndefined();
  });

  it('goes back from the organization form to the choice step', () => {
    const { fixture } = create({ new: true });
    buttonNamed('Back')?.click();
    fixture.detectChanges();
    expect(buttonNamed('Create organization')).toBeDefined();
    expect(heading('Organization details')).toBeUndefined();
  });

  it('previews the slug under the identifier field', () => {
    const { fixture } = create({ new: true });
    typeInto(input('Organization name'), 'Acme Corp', fixture);
    expect(document.querySelector('.org-form-step__slug')?.textContent).toBe('acme-corp');
  });
});
