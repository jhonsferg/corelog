import { ComponentFixture, TestBed } from '@angular/core/testing';
import { ActivatedRoute, convertToParamMap } from '@angular/router';
import {
  FederationApiService,
  LOCATION_ASSIGN,
  NotificationService,
  type AuthProviderInfo,
  type LinkedIdentities,
} from '@corelog/core';
import { Observable, of, throwError } from 'rxjs';
import { vi } from 'vitest';

import { ProfileConnectedAccountsSection } from './connected-accounts-section';

const PROVIDERS: AuthProviderInfo[] = [
  { id: 'github', name: 'GitHub' },
  { id: 'google', name: 'Google' },
];

const IDENTITIES: LinkedIdentities = {
  passwordSet: false,
  identities: [{ provider: 'github', email: 'ada@corelog.test', linkedAt: '2026-01-02T00:00:00Z' }],
};

interface Options {
  query?: Record<string, string>;
  link?: Observable<string>;
  unlink?: Observable<void>;
}

function setup(options: Options = {}) {
  const federation = {
    link: vi.fn((_provider: string) => options.link ?? of('https://google.example/consent')),
    unlink: vi.fn((_provider: string) => options.unlink ?? of(undefined)),
  };
  const notifications = { success: vi.fn(), error: vi.fn() };
  const assign = vi.fn<(url: string) => void>();
  TestBed.configureTestingModule({
    imports: [ProfileConnectedAccountsSection],
    providers: [
      { provide: FederationApiService, useValue: federation },
      { provide: NotificationService, useValue: notifications },
      { provide: LOCATION_ASSIGN, useValue: assign },
      {
        provide: ActivatedRoute,
        useValue: { snapshot: { queryParamMap: convertToParamMap(options.query ?? {}) } },
      },
    ],
  });
  const fixture: ComponentFixture<ProfileConnectedAccountsSection> = TestBed.createComponent(
    ProfileConnectedAccountsSection,
  );
  fixture.componentRef.setInput('identities', IDENTITIES);
  fixture.componentRef.setInput('providers', PROVIDERS);
  fixture.detectChanges();
  const changed = vi.fn();
  fixture.componentInstance.changed.subscribe(changed);
  return {
    fixture,
    el: fixture.nativeElement as HTMLElement,
    federation,
    notifications,
    assign,
    changed,
  };
}

function buttonOf(el: HTMLElement, provider: string): HTMLButtonElement | null {
  return el.querySelector<HTMLButtonElement>(`[data-provider="${provider}"] button`);
}

describe('ProfileConnectedAccountsSection', () => {
  it('shows the linked email and offers to link the providers that are not linked', () => {
    const { el } = setup();
    expect(el.querySelector('[data-provider="github"]')?.textContent).toContain(
      'Vinculada como ada@corelog.test',
    );
    expect(el.querySelector('[data-provider="google"]')?.textContent).toContain('No vinculada');
    expect(buttonOf(el, 'google')?.getAttribute('aria-label')).toBe('Vincular Google');
    expect(buttonOf(el, 'github')?.getAttribute('aria-label')).toBe('Desvincular GitHub');
  });

  it('starts the link with the provider and moves the browser to its consent page', async () => {
    const { fixture, el, federation, assign } = setup();
    buttonOf(el, 'google')?.click();
    await fixture.whenStable();
    expect(federation.link).toHaveBeenCalledWith('google');
    expect(assign).toHaveBeenCalledWith('https://google.example/consent');
  });

  it('asks to sign in again when the session is too old to link', async () => {
    const { fixture, el, notifications, assign } = setup({
      link: throwError(() => ({
        status: 403,
        code: 'auth.reauth_required',
        message: 'reauth',
        details: [],
      })),
    });
    buttonOf(el, 'google')?.click();
    await fixture.whenStable();

    expect(notifications.error).toHaveBeenCalledWith(
      expect.stringContaining('vuelve a entrar'),
    );
    expect(assign).not.toHaveBeenCalled();
  });

  it('unlinks a provider only after the confirmation and reloads the list', async () => {
    const { fixture, el, federation, notifications, changed } = setup();
    buttonOf(el, 'github')?.click();
    fixture.detectChanges();
    expect(federation.unlink).not.toHaveBeenCalled();

    const section = fixture.componentInstance as unknown as { confirmUnlink(): Promise<void> };
    await section.confirmUnlink();

    expect(federation.unlink).toHaveBeenCalledWith('github');
    expect(notifications.success).toHaveBeenCalledWith('GitHub se desvinculó de tu cuenta.');
    expect(changed).toHaveBeenCalledTimes(1);
  });

  it('explains that the only way in cannot be unlinked', async () => {
    const { fixture, el, notifications, changed } = setup({
      unlink: throwError(() => ({
        status: 409,
        code: 'auth.last_sign_in_method',
        message: 'last method',
        details: [],
      })),
    });
    buttonOf(el, 'github')?.click();
    fixture.detectChanges();

    const section = fixture.componentInstance as unknown as { confirmUnlink(): Promise<void> };
    await section.confirmUnlink();

    expect(notifications.error).toHaveBeenCalledWith(
      expect.stringContaining('único método para entrar'),
    );
    expect(changed).not.toHaveBeenCalled();
  });

  it('reports a link that came back failed from the provider', () => {
    const { notifications } = setup({ query: { error: 'link_failed' } });
    expect(notifications.error).toHaveBeenCalledWith(
      'No se pudo vincular la cuenta. Inténtalo de nuevo.',
    );
  });

  it('confirms a link that came back successful', () => {
    const { notifications } = setup({ query: { linked: 'google' } });
    expect(notifications.success).toHaveBeenCalledWith('Google quedó vinculada a tu cuenta.');
  });

  it('says the accounts could not be read when the list failed to load', () => {
    const { fixture, el } = setup();
    fixture.componentRef.setInput('unavailable', true);
    fixture.detectChanges();
    expect(el.textContent).toContain('No pudimos cargar tus cuentas conectadas');
  });
});
