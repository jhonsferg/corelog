import { signal } from '@angular/core';
import type { FormGroup } from '@angular/forms';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import {
  AuthStore,
  CountryStore,
  FederationApiService,
  FederatedSignup,
  FederatedSignupPayload,
  HOME_URL,
  LOCATION_ASSIGN,
  LegalStore,
  type Country,
  type LegalDocumentSummary,
} from '@corelog/core';
import { Observable, of, throwError } from 'rxjs';
import { vi } from 'vitest';

import { CompleteProfilePage } from './complete-profile-page';

const SIGNUP: FederatedSignup = {
  provider: 'github',
  email: 'ada@corelog.test',
  firstName: 'Ada',
  lastName: 'Lovelace',
};

const COUNTRIES: Country[] = [
  { code: 'PE', name: 'Perú', dialCode: '+51', example: '912345678', areas: [] },
];

const DOCUMENTS: LegalDocumentSummary[] = [
  ['privacy_policy', 'Política de privacidad', true],
  ['data_processing', 'Tratamiento de datos', true],
  ['terms_of_use', 'Términos de uso', true],
  ['communications', 'Comunicaciones', false],
].map(([slug, title, required]) => ({
  slug: slug as string,
  title: title as string,
  version: 1,
  summary: '',
  required: required as boolean,
  effectiveFrom: '2026-01-01T00:00:00Z',
}));

const REQUIRED_CONSENTS = DOCUMENTS.filter((d) => d.required).map((d) => ({
  slug: d.slug,
  version: d.version,
}));

interface Setup {
  fixture: ComponentFixture<CompleteProfilePage>;
  el: HTMLElement;
  complete: ReturnType<typeof vi.fn<(payload: FederatedSignupPayload) => Promise<void>>>;
  assign: ReturnType<typeof vi.fn<(url: string) => void>>;
}

async function setup(profile: Observable<FederatedSignup> = of(SIGNUP)): Promise<Setup> {
  const complete = vi
    .fn<(payload: FederatedSignupPayload) => Promise<void>>()
    .mockResolvedValue(undefined);
  const assign = vi.fn<(url: string) => void>();
  const legal = {
    documents: signal<readonly LegalDocumentSummary[]>(DOCUMENTS),
    status: signal('ready'),
    communications: signal(DOCUMENTS[3]),
    find: (slug: string) => DOCUMENTS.find((d) => d.slug === slug),
    load: () => Promise.resolve(),
    read: () => Promise.resolve(DOCUMENTS[0]),
  };
  const countries = {
    countries: signal<readonly Country[]>(COUNTRIES),
    status: signal('ready'),
    find: (code: string) => COUNTRIES.find((c) => c.code === code),
    defaultCountry: () => COUNTRIES[0],
    load: () => Promise.resolve(),
  };
  TestBed.configureTestingModule({
    imports: [CompleteProfilePage],
    providers: [
      provideRouter([]),
      { provide: AuthStore, useValue: { completeFederatedSignup: complete } },
      { provide: FederationApiService, useValue: { signupProfile: () => profile } },
      { provide: LegalStore, useValue: legal },
      { provide: CountryStore, useValue: countries },
      { provide: LOCATION_ASSIGN, useValue: assign },
      { provide: HOME_URL, useValue: '/workspace/' },
    ],
  });
  const fixture = TestBed.createComponent(CompleteProfilePage);
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement, complete, assign };
}

describe('CompleteProfilePage', () => {
  it('prefills the names from the provider and shows the email it will use', async () => {
    const { el } = await setup();
    expect(el.textContent).toContain('ada@corelog.test');
    expect(el.querySelector<HTMLInputElement>('input[autocomplete="given-name"]')?.value).toBe(
      'Ada',
    );
    expect(el.querySelector<HTMLInputElement>('input[autocomplete="family-name"]')?.value).toBe(
      'Lovelace',
    );
  });

  it('offers the way back to sign-in when the provider data cannot be read', async () => {
    const { el } = await setup(throwError(() => new Error('no signup cookie')));
    expect(el.textContent).toContain('No encontramos los datos');
    expect(el.querySelector('.complete-profile-page__link')?.getAttribute('href')).toBe('/login');
  });

  it('creates the account with the accepted documents and no phone when none was given', async () => {
    const { fixture, el, complete, assign } = await setup();
    const page = fixture.componentInstance as unknown as { form: FormGroup };
    page.form.controls['consents'].setValue(REQUIRED_CONSENTS);
    fixture.detectChanges();

    el.querySelector<HTMLButtonElement>('button[type="submit"]')?.click();
    await fixture.whenStable();

    expect(complete).toHaveBeenCalledTimes(1);
    const payload = complete.mock.calls[0][0];
    expect(payload).toMatchObject({
      firstName: 'Ada',
      lastName: 'Lovelace',
      consents: REQUIRED_CONSENTS,
    });
    expect(payload).not.toHaveProperty('phone');
    expect(assign).toHaveBeenCalledWith('/workspace/');
  });
});
