import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import {
  AccountSecurityApiService,
  AuthStore,
  FederationApiService,
  LOCATION_ASSIGN,
  NotificationService,
} from '@corelog/core';
import { of } from 'rxjs';
import { vi } from 'vitest';

import { ProfileSecuritySection } from './security-section';

interface Setup {
  fixture: ComponentFixture<ProfileSecuritySection>;
  el: HTMLElement;
  deactivateAccount: ReturnType<typeof vi.fn<(password: string) => unknown>>;
}

/** Account without a password (created through a provider) on a server with password sign-in switched off. */
async function setup(): Promise<Setup> {
  const deactivateAccount = vi.fn<(password: string) => unknown>(() => of(undefined));
  TestBed.configureTestingModule({
    imports: [ProfileSecuritySection],
    providers: [
      provideRouter([]),
      provideHttpClient(),
      provideHttpClientTesting(),
      { provide: AuthStore, useValue: { changePassword: vi.fn(), logout: vi.fn() } },
      {
        provide: AccountSecurityApiService,
        useValue: {
          listSessions: () => of([]),
          revokeSession: vi.fn(),
          revokeOtherSessions: vi.fn(),
          deactivateAccount,
        },
      },
      {
        provide: FederationApiService,
        useValue: {
          identities: () => of({ passwordSet: false, identities: [] }),
          providers: () => of({ password: false, providers: [] }),
          link: vi.fn(),
          unlink: vi.fn(),
        },
      },
      {
        provide: NotificationService,
        useValue: { success: vi.fn(), error: vi.fn() },
      },
      { provide: LOCATION_ASSIGN, useValue: vi.fn() },
    ],
  });
  const fixture = TestBed.createComponent(ProfileSecuritySection);
  fixture.detectChanges();
  await fixture.whenStable();
  fixture.detectChanges();
  return { fixture, el: fixture.nativeElement as HTMLElement, deactivateAccount };
}

describe('ProfileSecuritySection without a password', () => {
  it('replaces the password form with a hint and no reset link when password sign-in is off', async () => {
    const { el } = await setup();
    expect(el.querySelector('app-profile-password-form')).toBeNull();
    expect(el.textContent).toContain('entra con un proveedor y todavía no tiene contraseña');
    expect(el.querySelector('a[href="/forgot-password"]')).toBeNull();
  });

  it('deactivates the account without sending a password', async () => {
    const { fixture, deactivateAccount } = await setup();
    const section = fixture.componentInstance as unknown as {
      openDeactivate(): void;
      deactivate(): Promise<void>;
    };
    section.openDeactivate();
    await section.deactivate();
    expect(deactivateAccount).toHaveBeenCalledWith('');
  });
});
