import { Component, inject, signal, type Type } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { ActivatedRoute, Router, Routes, provideRouter } from '@angular/router';
import { RouterTestingHarness } from '@angular/router/testing';
import {
  LOCATION_ASSIGN,
  AuthStore,
  AvatarApiService,
  CurrentProjectStore,
  FavoritesStore,
  NotificationService,
  NotificationStore,
  NotificationStream,
  SecurityAlertActions,
  ProjectStore,
  SearchApiService,
  TeamStore,
  ThemeService,
  UiPreferencesService,
  type Project,
  type User,
} from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { AppShell } from './app-shell';
import { CreateIssueLauncher } from './create-issue-dialog';
import type { ShellOrg } from './navigation';
import { AppShellOrgSwitcher } from './shell-slots';

const adminUser: User = {
  id: 'u1',
  name: 'Ana Perez',
  email: 'ana@example.com',
  role: 'admin',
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

const demoProject: Project = {
  id: 'p1',
  organizationId: 'o1',
  key: 'DEM',
  name: 'Demo project',
  description: '',
  type: 'scrum',
  leadId: 'u1',
  visibility: 'private',
  archivedAt: null,
  createdAt: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
};

const acme: ShellOrg = { id: 'o1', name: 'Acme', slug: 'acme' };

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

@Component({ selector: 'app-route-page', template: '<p>{{ text }}</p>' })
class RoutePage {
  readonly text = inject(ActivatedRoute).snapshot.data['text'] as string;
}

@Component({
  imports: [AppShell],
  template: `<app-shell [org]="org" [canCreate]="true" [docsUrl]="docsUrl" />`,
})
class PlainHost {
  org: ShellOrg | null = null;
  docsUrl: string | null = null;
}

@Component({
  imports: [AppShell],
  template: `<app-shell [org]="acme" [canCreate]="true" />`,
})
class OrgHost {
  readonly acme = acme;
}

@Component({
  imports: [AppShell, AppShellOrgSwitcher],
  template: `<app-shell [org]="acme" [canCreate]="true"
    ><span appShellOrgSwitcher>Switcher real</span></app-shell
  >`,
})
class SwitcherHost {
  readonly acme = acme;
}

function routesFor(host: Type<unknown>): Routes {
  return [
    {
      path: '',
      component: host,
      children: [
        { path: 'issues', component: RoutePage, data: { text: 'Issue list' } },
        {
          path: 'projects/:id/board',
          component: RoutePage,
          data: { text: 'Project board' },
        },
        {
          path: 'projects/:id/backlog',
          component: RoutePage,
          data: { text: 'Project backlog' },
        },
        { path: 'projects/new', component: RoutePage, data: { text: 'New project' } },
        { path: 'profile', component: RoutePage, data: { text: 'Profile' } },
        {
          path: 'profile/security',
          component: RoutePage,
          data: { text: 'Account security' },
        },
      ],
    },
    { path: 'login', component: RoutePage, data: { text: 'Access screen' } },
  ];
}

interface Fakes {
  auth: {
    user: ReturnType<typeof signal<User | null>>;
    isAuthenticated: ReturnType<typeof signal<boolean>>;
    logout: ReturnType<typeof vi.fn>;
  };
  assign: ReturnType<typeof vi.fn>;
  projects: {
    projects: ReturnType<typeof signal<Project[]>>;
    fetchProjects: ReturnType<typeof vi.fn>;
  };
  current: {
    project: ReturnType<typeof signal<Project | null>>;
    error: ReturnType<typeof signal<unknown>>;
    isArchived: ReturnType<typeof signal<boolean>>;
    navItems: ReturnType<typeof signal<{ key: string; label: string; path: string }[]>>;
  };
  favorites: {
    starred: ReturnType<typeof signal<string[]>>;
    star: ReturnType<typeof vi.fn>;
    unstar: ReturnType<typeof vi.fn>;
    fetchFavorites: ReturnType<typeof vi.fn>;
  };
}

async function render(
  path: string,
  options: {
    host?: Type<unknown>;
    width?: number;
    projects?: Project[];
    user?: User | null;
    /** Project of the project store: null leaves it loading. */
    current?: Project | null;
    archived?: boolean;
  } = {},
): Promise<{ root: HTMLElement; fakes: Fakes; harness: RouterTestingHarness }> {
  setViewport(options.width ?? 1440);
  const fakes: Fakes = {
    auth: {
      user: signal<User | null>(options.user === undefined ? adminUser : options.user),
      isAuthenticated: signal(true),
      logout: vi.fn(),
    },
    assign: vi.fn(),
    projects: {
      projects: signal<Project[]>(options.projects ?? [demoProject]),
      fetchProjects: vi.fn(),
    },
    current: {
      project: signal<Project | null>(options.current ?? null),
      error: signal<unknown>(null),
      isArchived: signal(options.archived ?? false),
      navItems: signal([
        { key: 'board', label: 'Board', path: '/projects/DEM/board' },
        { key: 'backlog', label: 'Backlog', path: '/projects/DEM/backlog' },
        { key: 'sprints', label: 'Sprints', path: '/projects/DEM/sprints' },
      ]),
    },
    favorites: {
      starred: signal<string[]>([]),
      star: vi.fn(() => of(undefined)),
      unstar: vi.fn(() => of(undefined)),
      fetchFavorites: vi.fn(),
    },
  };
  TestBed.configureTestingModule({
    providers: [
      provideRouter(routesFor(options.host ?? PlainHost)),
      { provide: AuthStore, useValue: fakes.auth },
      { provide: LOCATION_ASSIGN, useValue: fakes.assign },
      { provide: ProjectStore, useValue: fakes.projects },
      { provide: CurrentProjectStore, useValue: fakes.current },
      {
        provide: FavoritesStore,
        useValue: {
          favorites: signal([]),
          recent: signal([]),
          favoritesLoading: signal(false),
          recentLoading: signal(false),
          favoritesError: signal(null),
          recentError: signal(null),
          isStarred: (id: string) => fakes.favorites.starred().includes(id),
          star: fakes.favorites.star,
          unstar: fakes.favorites.unstar,
          fetchFavorites: fakes.favorites.fetchFavorites,
          fetchRecent: vi.fn(),
        },
      },
      { provide: NotificationService, useValue: { error: vi.fn() } },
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
    ],
  });
  const harness = await RouterTestingHarness.create(path);
  harness.fixture.detectChanges();
  return { root: harness.fixture.nativeElement as HTMLElement, fakes, harness };
}

function byLabel(root: ParentNode, selector: string, label: string): HTMLElement | null {
  return root.querySelector<HTMLElement>(`${selector}[aria-label="${label}"]`);
}

/** Clicks the open menu row whose text matches. */
function clickMenuItem(text: string): void {
  const rows = document.querySelectorAll<HTMLElement>(
    '[role="menuitem"], [role="menuitemradio"], [role="menuitemcheckbox"]',
  );
  const match = Array.from(rows).find((item) => (item.textContent ?? '').trim().includes(text));
  if (!match) throw new Error(`menu item "${text}" not found`);
  match.click();
}

describe('AppShell', () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    delete (window as Partial<Window>).matchMedia;
    document.querySelectorAll('[role="dialog"], [role="menu"]').forEach((node) => node.remove());
  });

  it('puts the skip link first in the tab order and it moves focus to main', async () => {
    const { root } = await render('/issues');
    const focusable = Array.from(root.querySelectorAll<HTMLElement>('a[href], button, input'));
    expect(focusable[0]?.textContent).toContain('Skip to content');
    root.querySelector<HTMLAnchorElement>('a.app-shell__skip')?.click();
    expect(document.getElementById('main-content')).toBe(document.activeElement);
  });

  it('renders the landmarks: banner, main navigation, main and the context aside', async () => {
    const { root } = await render('/profile/security');
    expect(root.querySelector('header')).not.toBeNull();
    expect(root.querySelector('nav[aria-label="Principal"]')).not.toBeNull();
    expect(root.querySelector('main')?.id).toBe('main-content');
    expect(root.querySelector('aside[aria-label="My account"]')).not.toBeNull();
    expect(root.textContent).toContain('Account security');
  });

  it('titles the sidebar after its context and marks the active item with aria-current', async () => {
    const { root } = await render('/profile/security');
    const aside = root.querySelector<HTMLElement>('aside[aria-label="My account"]');
    expect(aside?.textContent).toContain('My account');
    expect(byLabel(aside as HTMLElement, 'a', 'Security')?.getAttribute('aria-current')).toBe(
      'page',
    );
    expect(byLabel(aside as HTMLElement, 'a', 'General')?.hasAttribute('aria-current')).toBe(false);
  });

  it('shows the project header and its sections in the project pages', async () => {
    const { root } = await render('/projects/DEM/board', { current: demoProject });
    const aside = root.querySelector('aside') as HTMLElement;
    expect(aside.getAttribute('aria-label')).toBe('Demo project');
    expect(aside.querySelector('[data-testid="sidebar-project-name"]')?.textContent).toContain(
      'Demo project',
    );
    expect(aside.querySelector('[data-testid="sidebar-project-key"]')?.textContent).toContain(
      'DEM',
    );
    const links = Array.from(aside.querySelectorAll('nav a')).map((a) => a.textContent?.trim());
    expect(links).toEqual(['Board', 'Backlog', 'Sprints']);
    expect(aside.querySelector('[aria-current="page"]')?.textContent).toContain('Board');
    expect(root.textContent).toContain('Project board');
  });

  it('marks the active section when the project is opened by its id', async () => {
    const { root } = await render('/projects/p1/backlog', { current: demoProject });
    const aside = root.querySelector('aside') as HTMLElement;
    expect(aside.querySelector('[aria-current="page"]')?.textContent).toContain('Backlog');
  });

  it('shows a placeholder, not a stale header, while the project loads', async () => {
    const { root } = await render('/projects/DEM/board');
    const aside = root.querySelector('aside') as HTMLElement;
    expect(aside.querySelector('[data-testid="sidebar-loading"]')).not.toBeNull();
    expect(aside.querySelector('[data-testid="sidebar-project"]')).toBeNull();
  });

  it('shows the archived badge of an archived project', async () => {
    const { root } = await render('/projects/DEM/board', { current: demoProject, archived: true });
    expect(root.querySelector('[data-testid="sidebar-project-archived"]')).not.toBeNull();
  });

  it('stars and unstars the project from the sidebar header', async () => {
    const { root, fakes, harness } = await render('/projects/DEM/board', { current: demoProject });
    expect(fakes.favorites.fetchFavorites).toHaveBeenCalled();
    const star = (): HTMLElement =>
      root.querySelector<HTMLElement>('[data-testid="sidebar-project-star"]') as HTMLElement;
    expect(star().getAttribute('aria-pressed')).toBe('false');
    star().click();
    expect(fakes.favorites.star).toHaveBeenCalledWith(
      expect.objectContaining({ id: 'p1', key: 'DEM' }),
    );
    fakes.favorites.starred.set(['p1']);
    harness.fixture.detectChanges();
    expect(star().getAttribute('aria-pressed')).toBe('true');
    star().click();
    expect(fakes.favorites.unstar).toHaveBeenCalledWith('p1');
  });

  it('has no sidebar when the project cannot be opened', async () => {
    const { root, fakes, harness } = await render('/projects/DEM/board');
    fakes.current.error.set({ status: 404 });
    harness.fixture.detectChanges();
    expect(root.querySelector('aside')).toBeNull();
  });

  it('treats /projects/new as a global page', async () => {
    const { root } = await render('/projects/new');
    expect(root.querySelector('aside')).toBeNull();
  });

  it('has no sidebar in the global context', async () => {
    const { root } = await render('/issues');
    expect(root.querySelector('aside')).toBeNull();
  });

  it('collapses below 1280 px by default and persists a manual choice', async () => {
    const { root } = await render('/profile/security', { width: 1100 });
    expect(root.querySelector('aside')?.getAttribute('data-collapsed')).toBe('true');
    byLabel(root, 'button', 'Expand side menu')?.click();
    expect(window.localStorage.getItem('corelog.sidebar')).toBe('expanded');
    expect(TestBed.inject(UiPreferencesService).sidebarCollapsed()).toBe(false);
  });

  it('starts the sidebar expanded when the user chose that before', async () => {
    window.localStorage.setItem('corelog.sidebar', 'expanded');
    const { root } = await render('/profile/security', { width: 1100 });
    expect(root.querySelector('aside')?.getAttribute('data-collapsed')).toBe('false');
  });

  it('replaces the sidebar with a drawer on mobile and opens it from the top bar', async () => {
    const { root, harness } = await render('/profile/security', { width: 390 });
    expect(root.querySelector('aside')).toBeNull();
    expect(root.querySelector('nav[aria-label="Principal"]')).toBeNull();
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = document.querySelector<HTMLElement>('nav[aria-label="Mobile navigation"]');
    expect(drawer).not.toBeNull();
    expect(drawer?.textContent).toContain('Security');
  });

  it('lists the project sections in the phone drawer on project pages', async () => {
    const { root, harness } = await render('/projects/DEM/board', {
      width: 390,
      current: demoProject,
    });
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = document.querySelector<HTMLElement>('nav[aria-label="Mobile navigation"]');
    expect(drawer).not.toBeNull();
    expect(drawer?.querySelector('[aria-label="Demo project"]')?.textContent).toContain('Backlog');
  });

  it('groups the drawer: the four menus expand with real entries and the context links follow', async () => {
    const { root, harness } = await render('/profile/security', { width: 390 });
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = document.querySelector<HTMLElement>('nav[aria-label="Mobile navigation"]');
    const toggles = Array.from(
      drawer?.querySelectorAll<HTMLButtonElement>('button[aria-expanded]') ?? [],
    );
    expect(toggles.map((item) => (item.textContent ?? '').trim())).toEqual([
      'Projects',
      'Filters',
      'Dashboards',
      'Teams',
    ]);
    expect(toggles.every((item) => item.getAttribute('aria-expanded') === 'false')).toBe(true);
    toggles[0].click();
    harness.fixture.detectChanges();
    expect(toggles[0].getAttribute('aria-expanded')).toBe('true');
    expect(drawer?.textContent).toContain('View all projects');
    expect(drawer?.textContent).toContain('Security');
  });

  it('moves focus into the drawer when it opens and back to the opener when it closes', async () => {
    const { root, harness } = await render('/profile/security', { width: 390 });
    const opener = byLabel(root, 'button', 'Open navigation menu') as HTMLButtonElement;
    opener.focus();
    opener.click();
    harness.fixture.detectChanges();
    TestBed.tick();
    expect(document.activeElement).toBe(byLabel(root, 'button', 'Close navigation'));
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    harness.fixture.detectChanges();
    TestBed.tick();
    expect(document.activeElement).toBe(opener);
  });

  it('closes the phone drawer on Escape and keeps its organization switcher mounted', async () => {
    const { root, harness } = await render('/profile/security', { width: 390 });
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = root.querySelector<HTMLElement>('.nav-drawer');
    expect(drawer?.classList.contains('nav-drawer--open')).toBe(true);
    document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' }));
    harness.fixture.detectChanges();
    expect(drawer?.classList.contains('nav-drawer--open')).toBe(false);
    expect(drawer?.getAttribute('aria-hidden')).toBe('true');
  });

  it('moves the primary menus into the drawer at 820 px and keeps the sidebar', async () => {
    const { root, harness } = await render('/profile/security', { width: 820 });
    expect(root.querySelector('nav[aria-label="Principal"]')).toBeNull();
    expect(root.querySelector('aside[aria-label="My account"]')).not.toBeNull();
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = document.querySelector<HTMLElement>('nav[aria-label="Mobile navigation"]');
    expect(drawer?.textContent).toContain('Projects');
    expect(drawer?.textContent).toContain('Teams');
    expect(drawer?.textContent).not.toContain('Organization');
  });

  it('puts the organization switcher inside the drawer on phones, not in the top bar', async () => {
    const { root, harness } = await render('/issues', { width: 390, host: SwitcherHost });
    expect(root.querySelector('header')?.textContent).not.toContain('Switcher real');
    byLabel(root, 'button', 'Open navigation menu')?.click();
    harness.fixture.detectChanges();
    const drawer = document.querySelector<HTMLElement>('nav[aria-label="Mobile navigation"]');
    expect(drawer?.textContent).toContain('Switcher real');
    expect(drawer?.textContent).toContain('Teams');
  });

  it('opens the shortcuts dialog from the help menu', async () => {
    const { root, harness } = await render('/issues');
    byLabel(root, 'button', 'Help')?.click();
    harness.fixture.detectChanges();
    clickMenuItem('Keyboard shortcuts');
    harness.fixture.detectChanges();
    const dialog = document.querySelector<HTMLElement>('[role="dialog"][aria-modal="true"]');
    expect(dialog?.textContent).toContain('Keyboard shortcuts');
  });
});

describe('AppShell user menu and shortcuts', () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    delete (window as Partial<Window>).matchMedia;
    document.querySelectorAll('[role="dialog"], [role="menu"]').forEach((node) => node.remove());
  });

  /** Opens the user menu and lets the menu render its items. */
  function openUserMenu(root: HTMLElement, harness: RouterTestingHarness): void {
    byLabel(root, 'button', 'Ana Perez menu')?.click();
    harness.fixture.detectChanges();
  }

  it('calls the store logout and moves the browser to the login page', async () => {
    const { root, fakes, harness } = await render('/issues');
    openUserMenu(root, harness);
    clickMenuItem('Sign out');
    expect(fakes.auth.logout).toHaveBeenCalledTimes(1);
    expect(fakes.assign).toHaveBeenCalledWith('/login');
  });

  it('opens the profile with a full-page move to the workspace', async () => {
    const { root, fakes, harness } = await render('/issues');
    openUserMenu(root, harness);
    clickMenuItem('My profile');
    expect(fakes.assign).toHaveBeenCalledWith('/workspace/profile');
  });

  it('changes the theme from the user menu and keeps the menu open', async () => {
    const { root, harness } = await render('/issues');
    openUserMenu(root, harness);
    clickMenuItem('Dark');
    harness.fixture.detectChanges();
    expect(TestBed.inject(ThemeService).mode()).toBe('dark');
    const dark = Array.from(document.querySelectorAll('[role="menuitemradio"]')).find((row) =>
      (row.textContent ?? '').includes('Dark'),
    );
    expect(dark?.getAttribute('aria-checked')).toBe('true');
    clickMenuItem('System');
    expect(TestBed.inject(ThemeService).mode()).toBe('system');
  });

  it('persists the density choice in corelog.density', async () => {
    const { root, harness } = await render('/issues');
    openUserMenu(root, harness);
    clickMenuItem('Compact density');
    expect(window.localStorage.getItem('corelog.density')).toBe('"compact"');
    expect(document.documentElement.dataset['density']).toBe('compact');
  });

  it('shows the organization name as plain text until the switcher exists', async () => {
    const { root } = await render('/issues', { host: OrgHost });
    expect(root.querySelector('header')?.textContent).toContain('Acme');
  });

  it('mounts the command palette once and opens it with Ctrl+K and with "/"', async () => {
    const { harness } = await render('/issues');
    const refresh = (): void => harness.fixture.detectChanges();
    const palettes = (): number =>
      document.querySelectorAll('[role="dialog"][aria-label="Command palette"]').length;
    expect(palettes()).toBe(0);
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true, bubbles: true }));
    refresh();
    expect(palettes()).toBe(1);
    document
      .querySelector('[role="dialog"][aria-label="Command palette"]')
      ?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    refresh();
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '/', bubbles: true }));
    refresh();
    expect(palettes()).toBe(1);
  });

  it('asks the create dialog to open with the c key instead of leaving the page', async () => {
    const { harness } = await render('/issues');
    // The dialog form needs the full store graph, so only the request is observed here.
    const open = vi
      .spyOn(TestBed.inject(CreateIssueLauncher), 'open')
      .mockImplementation(() => undefined);
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'c', bubbles: true }));
    harness.fixture.detectChanges();
    expect(open).toHaveBeenCalledTimes(1);
    expect(TestBed.inject(Router).url).toBe('/issues');
  });

  it('leaves "/" to the palette only: the header search field does not take focus', async () => {
    const { root } = await render('/issues');
    const search = root.querySelector<HTMLInputElement>(
      'input[aria-label="Search projects and issues"]',
    );
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '/', bubbles: true }));
    expect(search).not.toBe(document.activeElement);
  });
});

describe('AppShell project context', () => {
  beforeEach(() => {
    window.localStorage.clear();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    delete (window as Partial<Window>).matchMedia;
  });

  it('does not read the starred projects outside a project', async () => {
    const { fakes } = await render('/issues');
    expect(fakes.favorites.fetchFavorites).not.toHaveBeenCalled();
  });
});
