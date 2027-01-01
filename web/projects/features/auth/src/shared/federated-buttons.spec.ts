import { ComponentFixture, TestBed } from '@angular/core/testing';
import { LOCATION_ASSIGN, type AuthProviderInfo } from '@corelog/core';
import { vi } from 'vitest';

import { FederatedButtons } from './federated-buttons';

const PROVIDERS: AuthProviderInfo[] = [
  { id: 'github', name: 'GitHub' },
  { id: 'google', name: 'Google' },
];

function setup(
  providers: AuthProviderInfo[] = PROVIDERS,
  returnUrl: string | null = null,
): {
  fixture: ComponentFixture<FederatedButtons>;
  assign: ReturnType<typeof vi.fn<(url: string) => void>>;
} {
  const assign = vi.fn<(url: string) => void>();
  TestBed.configureTestingModule({
    imports: [FederatedButtons],
    providers: [{ provide: LOCATION_ASSIGN, useValue: assign }],
  });
  const fixture = TestBed.createComponent(FederatedButtons);
  fixture.componentRef.setInput('providers', providers);
  fixture.componentRef.setInput('returnUrl', returnUrl);
  fixture.detectChanges();
  return { fixture, assign };
}

function buttonOf(el: HTMLElement, id: string): HTMLButtonElement | null {
  return el.querySelector<HTMLButtonElement>(`[data-testid="federated-${id}"] button`);
}

describe('FederatedButtons', () => {
  it('renders one labelled button per provider inside a named group', () => {
    const { fixture } = setup();
    const el = fixture.nativeElement as HTMLElement;

    expect(el.querySelector('[role="group"]')?.getAttribute('aria-label')).toBe(
      'Iniciar sesión con un proveedor',
    );
    expect(buttonOf(el, 'github')?.getAttribute('aria-label')).toBe('Continuar con GitHub');
    expect(buttonOf(el, 'google')?.getAttribute('aria-label')).toBe('Continuar con Google');
  });

  it('starts the sign-in with the return path when the button is pressed', () => {
    const { fixture, assign } = setup(PROVIDERS, '/workspace/issues');
    buttonOf(fixture.nativeElement as HTMLElement, 'github')?.click();

    expect(assign).toHaveBeenCalledWith(
      '/api/v1/auth/oauth/github/start?redirect_to=%2Fworkspace%2Fissues',
    );
  });

  it('starts the sign-in without a return path when there is none', () => {
    const { fixture, assign } = setup([{ id: 'gitlab', name: 'GitLab' }]);
    buttonOf(fixture.nativeElement as HTMLElement, 'gitlab')?.click();

    expect(assign).toHaveBeenCalledWith('/api/v1/auth/oauth/gitlab/start');
  });

  it('renders nothing for an empty provider list', () => {
    const { fixture } = setup([]);
    expect((fixture.nativeElement as HTMLElement).querySelectorAll('p-button').length).toBe(0);
  });
});
