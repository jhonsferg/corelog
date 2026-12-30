import { Component, signal } from '@angular/core';
import { TestBed, type ComponentFixture } from '@angular/core/testing';
import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { provideRouter } from '@angular/router';
import { MessageService } from 'primeng/api';
import {
  API_URL,
  AuthStore,
  AvatarApiService,
  FavoritesStore,
  NotificationStore,
  NotificationStream,
  SecurityAlertActions,
  ProjectStore,
  SearchApiService,
  TeamStore,
  type User,
} from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { DEFAULT_SHELL_NAV_CONFIG } from './navigation';
import { TopBar } from './top-bar';

const user: User = {
  id: 'u1',
  name: 'Luis Ruiz',
  email: 'luis@example.com',
  role: 'user',
  teamId: null,
  displayName: '',
  jobTitle: '',
  department: '',
  avatarKey: null,
  timezone: 'UTC',
  createdAt: '2026-01-01T00:00:00Z',
  lastLoginAt: null,
  emailVerifiedAt: null,
};

/** Minimal matchMedia: "(max-width: Npx)" matches when the viewport is at most N px wide. */
function setViewport(width: number): void {
  window.matchMedia = ((query: string) => {
    const max = /max-width:\s*([\d.]+)px/.exec(query);
    return {
      matches: max ? width <= Number(max[1]) : false,
      media: query,
      onchange: null,
      addListener: () => undefined,
      removeListener: () => undefined,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
      dispatchEvent: () => false,
    } as MediaQueryList;
  }) as typeof window.matchMedia;
}

@Component({
  imports: [TopBar],
  template: `
    <ng-template #switcher><span>Switcher real</span></ng-template>
    <app-top-bar
      [menus]="menus"
      [canCreate]="canCreate"
      [orgName]="orgName"
      [orgSwitcher]="withSwitcher ? switcher : null"
      [showMenuButton]="showMenu"
    />
  `,
})
class TopBarHost {
  readonly menus = DEFAULT_SHELL_NAV_CONFIG.menus;
  canCreate = true;
  orgName: string | null = null;
  withSwitcher = false;
  showMenu = false;
}

describe('TopBar', () => {
  let host: TopBarHost;
  let fixture: ComponentFixture<TopBarHost>;
  let el: HTMLElement;

  function render(options: Partial<TopBarHost> = {}, width = 1440): void {
    setViewport(width);
    TestBed.configureTestingModule({
      imports: [TopBarHost],
      providers: [
        provideRouter([]),
        {
          provide: AuthStore,
          useValue: {
            user: signal<User | null>(user),
            isAuthenticated: signal(true),
            logout: vi.fn(),
          },
        },
        {
          provide: ProjectStore,
          useValue: { projects: signal([]), status: signal('idle'), fetchProjects: vi.fn() },
        },
        {
          provide: FavoritesStore,
          useValue: {
            favorites: signal([]),
            recent: signal([]),
            favoritesLoading: signal(false),
            recentLoading: signal(false),
            favoritesError: signal(null),
            recentError: signal(null),
            fetchFavorites: vi.fn(),
            fetchRecent: vi.fn(),
          },
        },
        { provide: TeamStore, useValue: { teams: signal([]), fetchTeams: vi.fn() } },
        { provide: NotificationStream, useValue: { start: vi.fn() } },
        { provide: SecurityAlertActions, useValue: {} },
        {
          provide: NotificationStore,
          useValue: {
            unreadCount: signal(0),
            items: signal([]),
            startPolling: vi.fn(),
            stopPolling: vi.fn(),
            loadList: vi.fn(),
            markRead: vi.fn(() => of(undefined)),
            markAllRead: vi.fn(() => of(undefined)),
          },
        },
        { provide: AvatarApiService, useValue: { getAvatar: () => of(null) } },
        { provide: SearchApiService, useValue: { search: () => of([]) } },
        // The create dialog builds its stores when it opens: they need the HTTP stack and the toasts.
        provideHttpClient(),
        provideHttpClientTesting(),
        MessageService,
        { provide: API_URL, useValue: '/api/v1' },
      ],
    });
    fixture = TestBed.createComponent(TopBarHost);
    host = fixture.componentInstance;
    Object.assign(host, options);
    fixture.detectChanges();
    el = fixture.nativeElement as HTMLElement;
  }

  const button = (name: string): HTMLButtonElement | null =>
    el.querySelector<HTMLButtonElement>(`button[aria-label="${name}"]`);

  beforeEach(() => {
    window.localStorage.clear();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    delete (window as Partial<Window>).matchMedia;
  });

  it('shows the primary menus and Teams to every user', () => {
    render();
    const nav = el.querySelector('nav[aria-label="Principal"]') as HTMLElement;
    expect(nav.textContent).toContain('Projects');
    expect(nav.textContent).toContain('Filters');
    expect(nav.textContent).toContain('Dashboards');
    expect(nav.textContent).toContain('Teams');
  });

  it('keeps Teams in the menus for every role', () => {
    render({ canCreate: false });
    const nav = el.querySelector('nav[aria-label="Principal"]') as HTMLElement;
    expect(nav.textContent).toContain('Teams');
  });

  it('hides the Create button when the shell does not allow creating (no signed-in user)', () => {
    render({ canCreate: false });
    expect(el.querySelector('button.top-bar__create')).toBeNull();
    expect(el.querySelector('nav[aria-label="Principal"]')?.textContent).toContain('Projects');
  });

  it('opens the create dialog from the Create button', () => {
    render();
    el.querySelector<HTMLButtonElement>('button.top-bar__create')?.click();
    fixture.detectChanges();
    const dialog = document.querySelector('[role="dialog"]');
    expect(dialog?.textContent).toContain('Create issue');
  });

  it('does not render the pending Notes button', () => {
    render();
    expect(button('Notes (coming soon)')).toBeNull();
    expect(el.querySelector('app-notes-button')).toBeNull();
  });

  it('gives every icon-only button of the bar an accessible name', () => {
    render();
    const buttons = Array.from(el.querySelectorAll<HTMLButtonElement>('header button'));
    expect(buttons.length).toBeGreaterThanOrEqual(5);
    for (const item of buttons) {
      const name = (item.getAttribute('aria-label') ?? item.textContent ?? '').trim();
      expect(name).not.toBe('');
    }
  });

  it('shows the Ctrl K hint in the search field', () => {
    render();
    expect(el.querySelector('.global-search__hint')?.textContent).toMatch(/Ctrl K|⌘ K/);
  });

  it('lists the documentation entry in the help menu only when it is configured', () => {
    render();
    button('Help')?.click();
    fixture.detectChanges();
    expect(document.body.textContent).toContain('Keyboard shortcuts');
    expect(document.body.textContent).not.toContain('Documentation');
  });

  it('renders the real org switcher slot instead of the organization name', () => {
    render({ withSwitcher: true, orgName: 'Acme' });
    expect(el.textContent).toContain('Switcher real');
    expect(el.textContent).not.toContain('Acme');
  });

  it('shows the menu button only when the shell asks for it', () => {
    render();
    expect(button('Open navigation menu')).toBeNull();
    fixture.destroy();
    TestBed.resetTestingModule();
    render({ showMenu: true });
    expect(button('Open navigation menu')).not.toBeNull();
  });
});

describe('TopBar responsive layout', () => {
  let host: TopBarHost;
  let fixture: ComponentFixture<TopBarHost>;
  let el: HTMLElement;

  function render(options: Partial<TopBarHost>, width: number): void {
    setViewport(width);
    TestBed.configureTestingModule({
      imports: [TopBarHost],
      providers: [
        provideRouter([]),
        {
          provide: AuthStore,
          useValue: {
            user: signal<User | null>(user),
            isAuthenticated: signal(true),
            logout: vi.fn(),
          },
        },
        {
          provide: ProjectStore,
          useValue: { projects: signal([]), status: signal('idle'), fetchProjects: vi.fn() },
        },
        {
          provide: FavoritesStore,
          useValue: {
            favorites: signal([]),
            recent: signal([]),
            favoritesLoading: signal(false),
            recentLoading: signal(false),
            favoritesError: signal(null),
            recentError: signal(null),
            fetchFavorites: vi.fn(),
            fetchRecent: vi.fn(),
          },
        },
        { provide: TeamStore, useValue: { teams: signal([]), fetchTeams: vi.fn() } },
        { provide: NotificationStream, useValue: { start: vi.fn() } },
        { provide: SecurityAlertActions, useValue: {} },
        {
          provide: NotificationStore,
          useValue: {
            unreadCount: signal(0),
            items: signal([]),
            startPolling: vi.fn(),
            stopPolling: vi.fn(),
            loadList: vi.fn(),
            markRead: vi.fn(() => of(undefined)),
            markAllRead: vi.fn(() => of(undefined)),
          },
        },
        { provide: AvatarApiService, useValue: { getAvatar: () => of(null) } },
        { provide: SearchApiService, useValue: { search: () => of([]) } },
        // The create dialog builds its stores when it opens: they need the HTTP stack and the toasts.
        provideHttpClient(),
        provideHttpClientTesting(),
        MessageService,
        { provide: API_URL, useValue: '/api/v1' },
      ],
    });
    fixture = TestBed.createComponent(TopBarHost);
    host = fixture.componentInstance;
    Object.assign(host, options);
    fixture.detectChanges();
    el = fixture.nativeElement as HTMLElement;
  }

  const button = (name: string): HTMLButtonElement | null =>
    el.querySelector<HTMLButtonElement>(`button[aria-label="${name}"]`);

  beforeEach(() => {
    window.localStorage.clear();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    delete (window as Partial<Window>).matchMedia;
  });

  it('at 1280 px shows the full bar: menus, text Create and search field', () => {
    render({ showMenu: true, orgName: 'Acme', withSwitcher: true }, 1280);
    expect(el.querySelector('nav[aria-label="Principal"]')?.textContent).toContain('Teams');
    expect(el.querySelector('button.top-bar__create')?.textContent).toContain('Create');
    expect(el.querySelector('input[aria-label="Search projects and issues"]')).not.toBeNull();
    expect(el.textContent).toContain('Switcher real');
    expect(button('Search')).toBeNull();
  });

  it('at 1100 px keeps the menus but turns the search field into an icon', () => {
    render({}, 1100);
    expect(el.querySelector('nav[aria-label="Principal"]')).not.toBeNull();
    expect(el.querySelector('input[aria-label="Search projects and issues"]')).toBeNull();
    expect(button('Search')).not.toBeNull();
  });

  it('at 820 px collapses the menus into the Menu button and keeps Create, switcher, search icon and avatar', () => {
    render({ showMenu: true, orgName: 'Acme', withSwitcher: true }, 820);
    expect(el.querySelector('nav[aria-label="Principal"]')).toBeNull();
    expect(button('Open navigation menu')?.textContent).toContain('Menu');
    expect(el.querySelector('button.top-bar__create')?.textContent).toContain('Create');
    expect(el.textContent).toContain('Switcher real');
    expect(button('Search')).not.toBeNull();
    expect(button('Luis Ruiz menu')).not.toBeNull();
  });

  it('at 390 px shows icon-only controls, the logo icon and no org switcher in the bar', () => {
    render({ showMenu: true, orgName: 'Acme', withSwitcher: true }, 390);
    const create = button('Create');
    expect(create?.textContent?.trim()).toBe('');
    expect(create?.querySelector('app-shell-icon')).not.toBeNull();
    expect(button('Open navigation menu')?.textContent?.trim()).toBe('');
    expect(button('Search')).not.toBeNull();
    expect(button('Luis Ruiz menu')).not.toBeNull();
    expect(el.textContent).not.toContain('Switcher real');
    const brand = el.querySelector('a[aria-label="CoreLog, go to issues"] img');
    expect(brand?.getAttribute('src')).toBe('/brand/corelog-icon-64.png');
  });

  it('opens the command palette from the icon search button', () => {
    render({}, 820);
    button('Search')?.click();
    fixture.detectChanges();
    expect(document.querySelector('[role="dialog"][aria-label="Command palette"]')).not.toBeNull();
  });
});
