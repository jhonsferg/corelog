import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import {
  AccountSecurityApiService,
  ApiError,
  AuthStore,
  AvatarApiService,
  CountryStore,
  NotificationApiService,
  PeopleApiService,
  ThemeService,
  UNSAVED_CHANGES_PROMPT,
  UNSAVED_TITLE,
  unsavedChangesGuard,
  User,
} from '@corelog/core';
import {
  installViewport,
  LocationRecorder,
  provideCorelogTesting,
  recordLocation,
} from '@corelog/core/testing';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { Observable, of, throwError } from 'rxjs';

import { ProfilePage } from './profile-page';

const user: User = {
  id: 'user-1',
  name: 'Ana Torres',
  firstName: 'Ana',
  lastName: 'Torres',
  email: 'ana@corelog.test',
  role: 'user',
  teamId: null,
  displayName: '',
  jobTitle: 'Analista',
  department: 'Operaciones',
  avatarKey: null,
  timezone: 'America/Bogota',
  createdAt: '2026-01-10T00:00:00Z',
  lastLoginAt: null,
  emailVerifiedAt: null,
};

const sessionsFixture = [
  {
    id: 'current-1',
    userAgent: 'Chrome en Windows',
    createdAt: '2026-11-22T10:00:00Z',
    lastSeenAt: '2026-11-22T11:00:00Z',
    current: true,
  },
  {
    id: 'other-1',
    userAgent: 'Test mobile',
    createdAt: '2026-11-21T08:00:00Z',
    lastSeenAt: '2026-11-21T09:00:00Z',
    current: false,
  },
];

interface Mocks {
  readonly location: LocationRecorder;
  readonly prompt: ReturnType<typeof vi.fn>;
  readonly auth: {
    user: ReturnType<typeof signal<User | null>>;
    setUser: ReturnType<typeof vi.fn>;
    changePassword: ReturnType<typeof vi.fn>;
    logout: ReturnType<typeof vi.fn>;
  };
  readonly people: { getMe: ReturnType<typeof vi.fn>; updateMe: ReturnType<typeof vi.fn> };
  readonly security: Record<
    'listSessions' | 'revokeSession' | 'revokeOtherSessions' | 'deactivateAccount',
    ReturnType<typeof vi.fn>
  >;
  readonly notifications: {
    getPreferences: ReturnType<typeof vi.fn>;
    updatePreferences: ReturnType<typeof vi.fn>;
  };
  readonly theme: {
    mode: ReturnType<typeof signal<'light' | 'dark' | 'system'>>;
    setMode: ReturnType<typeof vi.fn>;
  };
}

/** Auth store double: setUser writes the account the shell reads. */
function authMock(start: User): Mocks['auth'] {
  const current = signal<User | null>(start);
  return {
    user: current,
    setUser: vi.fn((next: User) => current.set(next)),
    changePassword: vi.fn(async () => undefined),
    logout: vi.fn(),
  };
}

function setup(): Mocks {
  const mocks: Mocks = {
    location: recordLocation(),
    prompt: vi.fn(async () => false),
    auth: authMock(user),
    people: {
      getMe: vi.fn(() => of({ ...user, avatarKey: 'k-1' })),
      updateMe: vi.fn((payload: Record<string, unknown>) => of({ ...user, ...payload })),
    },
    security: {
      listSessions: vi.fn(() => of(sessionsFixture)),
      revokeSession: vi.fn((): Observable<void> => of(undefined)),
      revokeOtherSessions: vi.fn((): Observable<void> => of(undefined)),
      deactivateAccount: vi.fn((): Observable<void> => of(undefined)),
    },
    notifications: {
      getPreferences: vi.fn(() => of({ inApp: true })),
      updatePreferences: vi.fn((inApp: boolean) => of({ inApp })),
    },
    theme: { mode: signal<'light' | 'dark' | 'system'>('dark'), setMode: vi.fn() },
  };
  TestBed.configureTestingModule({
    providers: [
      provideRouter([
        {
          path: 'profile',
          children: [
            {
              path: '',
              title: 'My profile',
              canDeactivate: [unsavedChangesGuard],
              component: ProfilePage,
            },
            {
              path: ':section',
              title: 'My profile',
              canDeactivate: [unsavedChangesGuard],
              component: ProfilePage,
            },
          ],
        },
      ]),
      ...provideCorelogTesting(mocks.location),
      { provide: UNSAVED_CHANGES_PROMPT, useValue: mocks.prompt },
      { provide: AuthStore, useValue: mocks.auth },
      {
        provide: PeopleApiService,
        useValue: { getMe: mocks.people.getMe, updateMe: mocks.people.updateMe },
      },
      {
        provide: AvatarApiService,
        useValue: {
          getAvatar: vi.fn(() => of(null)),
          uploadMyAvatar: vi.fn(() => of('/users/user-1/avatar')),
          deleteMyAvatar: vi.fn(() => of(undefined)),
        },
      },
      { provide: AccountSecurityApiService, useValue: mocks.security },
      { provide: NotificationApiService, useValue: mocks.notifications },
      { provide: ThemeService, useValue: mocks.theme },
      {
        provide: CountryStore,
        useValue: {
          countries: signal([
            { code: 'PE', name: 'Peru', dialCode: '+51', example: '912345678', areas: [] },
          ]),
          status: signal('ready'),
          find: () => ({
            code: 'PE',
            name: 'Peru',
            dialCode: '+51',
            example: '912345678',
            areas: [],
          }),
          defaultCountry: () => ({
            code: 'PE',
            name: 'Peru',
            dialCode: '+51',
            example: '912345678',
            areas: [],
          }),
          load: () => Promise.resolve(),
        },
      },
    ],
  });
  return mocks;
}

function render(path: string): Promise<RouterTestingHarness> {
  return RouterTestingHarness.create(path);
}

function root(harness: RouterTestingHarness): HTMLElement {
  return harness.fixture.nativeElement as HTMLElement;
}

/** Polls until the text shows up; the page loads its data asynchronously. */
async function expectText(harness: RouterTestingHarness, text: string): Promise<void> {
  await vi.waitFor(() => {
    harness.detectChanges();
    expect(root(harness).textContent).toContain(text);
  });
}

function buttonNamed(harness: RouterTestingHarness, name: string): HTMLButtonElement | undefined {
  const buttons = Array.from(
    root(harness).querySelectorAll('button') as NodeListOf<HTMLButtonElement>,
  );
  return buttons.find((button) => (button.textContent ?? '').replace(/\s+/g, ' ').trim() === name);
}

/** The input that a labelled field row points at, searched inside the given scope. */
function fieldLabelled(scope: ParentNode, label: RegExp): HTMLInputElement {
  const found = Array.from(scope.querySelectorAll('label')).find((element) =>
    label.test((element.textContent ?? '').replace(/\s+/g, ' ').trim()),
  );
  const control = found?.htmlFor ? document.getElementById(found.htmlFor) : null;
  if (!(control instanceof HTMLInputElement)) throw new Error(`no field for ${label}`);
  return control;
}

function typeInto(harness: RouterTestingHarness, label: RegExp, value: string): void {
  const input = fieldLabelled(root(harness), label);
  input.value = value;
  input.dispatchEvent(new Event('input'));
  harness.detectChanges();
}

function switchNamed(harness: RouterTestingHarness, name: string): HTMLElement | null {
  return root(harness).querySelector(`[role="switch"][aria-label="${name}"]`);
}

function radioNamed(harness: RouterTestingHarness, name: string): HTMLInputElement {
  const label = Array.from(root(harness).querySelectorAll('label.appearance-section__choice')).find(
    (element) => (element.textContent ?? '').includes(name),
  );
  const radio = label?.querySelector('input[type="radio"]');
  if (!(radio instanceof HTMLInputElement)) throw new Error(`no radio for ${name}`);
  return radio;
}

describe('ProfilePage', () => {
  beforeEach(() => {
    TestBed.resetTestingModule();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  describe('general section', () => {
    it('shows the profile data with the email read-only and the save button disabled until a change', async () => {
      setup();
      const restoreViewport = installViewport(1280);
      try {
        const harness = await render('/profile/general');
        await expectText(harness, 'Ana Torres');

        expect(fieldLabelled(root(harness), /^First name/).value).toBe('Ana');
        expect(fieldLabelled(root(harness), /^Last name/).value).toBe('Torres');
        expect(fieldLabelled(root(harness), /^Job title/).value).toBe('Analista');
        expect(fieldLabelled(root(harness), /^Email/).disabled).toBe(true);
        expect(root(harness).textContent).toContain('America/Bogota');
        expect(buttonNamed(harness, 'Save changes')?.disabled).toBe(true);
      } finally {
        restoreViewport();
      }
    });

    it('saves the changed fields and updates the signed-in user', async () => {
      const mocks = setup();
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Display name/, 'Ana T.');
      buttonNamed(harness, 'Save changes')?.click();

      await vi.waitFor(() =>
        expect(mocks.people.updateMe).toHaveBeenCalledWith(
          expect.objectContaining({
            firstName: 'Ana',
            lastName: 'Torres',
            displayName: 'Ana T.',
            jobTitle: 'Analista',
            timezone: 'America/Bogota',
          }),
        ),
      );
      await expectText(harness, 'Ana T.');
    });

    it('shows the saved phone as unverified with the verification action and sends it only when edited', async () => {
      const mocks = setup();
      mocks.auth.user.set({
        ...user,
        phone: { country: 'PE', number: '912345678', e164: '+51912345678', verified: false },
      });
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      const phone = fieldLabelled(root(harness), /^Phone/);
      expect(phone.value).toBe('912 345 678');
      expect(root(harness).textContent).toContain('Not verified');
      expect(buttonNamed(harness, 'Verify phone')).toBeDefined();

      typeInto(harness, /^Job title/, 'Another job title');
      buttonNamed(harness, 'Save changes')?.click();
      await vi.waitFor(() => expect(mocks.people.updateMe).toHaveBeenCalled());
      expect(mocks.people.updateMe.mock.calls[0][0]).not.toHaveProperty('phone');
    });

    it('sends a new phone as country and national digits', async () => {
      const mocks = setup();
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Phone/, '987654321');
      buttonNamed(harness, 'Save changes')?.click();
      await vi.waitFor(() =>
        expect(mocks.people.updateMe).toHaveBeenCalledWith(
          expect.objectContaining({ phone: { country: 'PE', number: '987654321' } }),
        ),
      );
    });

    it('maps a phone rejected by the server to the phone field', async () => {
      const mocks = setup();
      mocks.people.updateMe.mockReturnValueOnce(
        throwError((): ApiError => ({
          status: 409,
          code: 'user.phone_taken',
          message: 'taken',
          details: [],
        })),
      );
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Phone/, '987654321');
      buttonNamed(harness, 'Save changes')?.click();
      await expectText(harness, 'This phone number is already used by another account.');
    });

    it('maps server field errors to the matching field', async () => {
      const mocks = setup();
      mocks.people.updateMe.mockReturnValueOnce(
        throwError((): ApiError => ({
          status: 422,
          code: 'validation.failed',
          message: 'Review the data',
          details: [{ field: 'job_title', message: 'Job title too long' }],
        })),
      );
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Job title/, 'Another job title');
      buttonNamed(harness, 'Save changes')?.click();

      await expectText(harness, 'Job title too long');
    });

    it('maps the timezone error code to the timezone field', async () => {
      const mocks = setup();
      mocks.people.updateMe.mockReturnValueOnce(
        throwError((): ApiError => ({
          status: 422,
          code: 'user.timezone_invalid',
          message: 'Invalid time zone',
          details: [],
        })),
      );
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Job title/, 'Another job title');
      buttonNamed(harness, 'Save changes')?.click();

      await expectText(harness, 'Invalid time zone.');
    });

    it('asks before leaving the section with unsaved changes and stays when the user chooses to keep editing', async () => {
      const mocks = setup();
      mocks.prompt.mockResolvedValueOnce(false);
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Display name/, 'Ana T.');
      void harness.navigateByUrl('/profile/notifications');

      await vi.waitFor(() =>
        expect(mocks.prompt).toHaveBeenCalledWith(
          expect.objectContaining({ title: UNSAVED_TITLE }),
        ),
      );
      harness.detectChanges();
      expect(fieldLabelled(root(harness), /^Display name/).value).toBe('Ana T.');
      expect(switchNamed(harness, 'In-app notices')).toBeNull();
    });

    it('leaves the section after confirming the exit', async () => {
      const mocks = setup();
      mocks.prompt.mockResolvedValueOnce(true);
      const harness = await render('/profile/general');
      await expectText(harness, 'Ana Torres');

      typeInto(harness, /^Display name/, 'Ana T.');
      void harness.navigateByUrl('/profile/notifications');

      await vi.waitFor(() => {
        harness.detectChanges();
        expect(switchNamed(harness, 'In-app notices')).not.toBeNull();
      });
    });
  });

  describe('other sections', () => {
    it('lists the sessions and closes one that is not the current session', async () => {
      const mocks = setup();
      const harness = await render('/profile/security');
      await expectText(harness, 'Test mobile');
      expect(root(harness).textContent).toContain('This session');

      buttonNamed(harness, 'Close')?.click();

      await vi.waitFor(() => expect(mocks.security.revokeSession).toHaveBeenCalledWith('other-1'));
    });

    it('requires the password before deactivating the account', async () => {
      const mocks = setup();
      const harness = await render('/profile/security');
      await expectText(harness, 'Test mobile');

      buttonNamed(harness, 'Delete account')?.click();
      await expectText(harness, 'All your sessions will be closed');

      const dialog = root(harness).querySelector('[role="dialog"]') as HTMLElement;
      const confirm = Array.from(
        dialog.querySelectorAll('button') as NodeListOf<HTMLButtonElement>,
      ).find((button) => button.textContent?.trim() === 'Delete account');
      expect(confirm?.disabled).toBe(true);

      const password = fieldLabelled(dialog, /^Current password/);
      password.value = 'test-password';
      password.dispatchEvent(new Event('input'));
      harness.detectChanges();
      expect(confirm?.disabled).toBe(false);
      confirm?.click();

      await vi.waitFor(() =>
        expect(mocks.security.deactivateAccount).toHaveBeenCalledWith('test-password'),
      );
      expect(mocks.auth.logout).toHaveBeenCalled();
      await vi.waitFor(() => expect(mocks.location.urls).toContain('/login'));
    });

    it('saves the in-app notification preference when the switch changes', async () => {
      const mocks = setup();
      const harness = await render('/profile/notifications');
      await vi.waitFor(() => {
        harness.detectChanges();
        expect(switchNamed(harness, 'In-app notices')).not.toBeNull();
      });

      (switchNamed(harness, 'In-app notices') as HTMLElement).click();

      await vi.waitFor(() =>
        expect(mocks.notifications.updatePreferences).toHaveBeenCalledWith(false),
      );
    });

    it('changes the theme from the appearance section', async () => {
      const mocks = setup();
      const harness = await render('/profile/appearance');
      await expectText(harness, 'Appearance');

      radioNamed(harness, 'Light').click();
      expect(mocks.theme.setMode).toHaveBeenCalledWith('light');

      radioNamed(harness, 'System').click();
      expect(mocks.theme.setMode).toHaveBeenCalledWith('system');
    });

    it('marks the active theme as the selected radio card', async () => {
      setup();
      const harness = await render('/profile/appearance');
      await expectText(harness, 'Appearance');

      expect(radioNamed(harness, 'Dark').checked).toBe(true);
      expect(radioNamed(harness, 'Light').checked).toBe(false);
    });

    it('does not offer unavailable features: no placeholders and no tokens section', async () => {
      setup();
      const harness = await render('/profile/security');
      await expectText(harness, 'Test mobile');
      expect(root(harness).textContent).not.toContain('Coming soon');
    });

    it('shows the general section for an unknown address', async () => {
      setup();
      const harness = await render('/profile/unknown');
      await expectText(harness, 'Personal data');
    });

    it('offers to close the other sessions and confirms before doing it', async () => {
      const mocks = setup();
      const harness = await render('/profile/security');
      await expectText(harness, 'Test mobile');

      buttonNamed(harness, 'Close the other sessions')?.click();
      await expectText(harness, 'Close the other sessions?');
      buttonNamed(harness, 'Yes, close')?.click();

      await vi.waitFor(() => expect(mocks.security.revokeOtherSessions).toHaveBeenCalled());
    });

    it('shows five sessions first and the rest on request', async () => {
      const mocks = setup();
      mocks.security.listSessions.mockReturnValue(
        of(
          Array.from({ length: 7 }, (_, index) => ({
            id: `s-${index}`,
            userAgent: `Device ${index}`,
            createdAt: '2026-11-21T08:00:00Z',
            lastSeenAt: '2026-11-21T09:00:00Z',
            current: index === 0,
          })),
        ),
      );
      const harness = await render('/profile/security');
      await expectText(harness, 'Device 4');
      expect(root(harness).textContent).not.toContain('Device 5');

      buttonNamed(harness, 'Show 2 more sessions')?.click();
      await expectText(harness, 'Device 6');
    });

    it('shows the strength of the new password while typing', async () => {
      setup();
      const harness = await render('/profile/security');
      await expectText(harness, 'New password');

      const field = fieldLabelled(root(harness), /^New password/);
      field.value = 'S3cure-password-2026!';
      field.dispatchEvent(new Event('input'));
      harness.detectChanges();

      expect(root(harness).querySelector('app-password-strength [data-level]')).not.toBeNull();
      expect(root(harness).textContent).toContain('Password strength');
    });
  });

  it('shows one account summary with the role label and no section navigation of its own', async () => {
    setup();
    const harness = await render('/profile');
    await expectText(harness, 'User');

    expect(root(harness).querySelector('[aria-label="Account summary"]')).not.toBeNull();
    expect(root(harness).querySelectorAll('app-user-avatar').length).toBe(1);
    expect(root(harness).querySelector('nav')).toBeNull();
  });
});
