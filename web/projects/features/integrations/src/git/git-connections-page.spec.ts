import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { CurrentProjectStore, GitConnectionApiService, type GitConnection } from '@corelog/core';
import { provideCorelogTesting } from '@corelog/core/testing';
import { of } from 'rxjs';
import { afterEach, describe, expect, it, vi } from 'vitest';

import { GitConnectionsPage } from './git-connections-page';

const CONNECTION: GitConnection = {
  id: 'c1',
  projectId: 'p-1',
  provider: 'github',
  name: 'API backend',
  createdBy: null,
  createdAt: '2026-01-01T00:00:00Z',
};

async function mount(options: { permissions?: string[]; connections?: GitConnection[] } = {}) {
  const permissions = options.permissions ?? ['manage_members'];
  const api = {
    list: vi.fn(() => of(options.connections ?? [CONNECTION])),
    create: vi.fn(),
    remove: vi.fn(() => of(undefined)),
  };
  TestBed.configureTestingModule({
    providers: [
      provideCorelogTesting(),
      { provide: GitConnectionApiService, useValue: api },
      {
        provide: CurrentProjectStore,
        useValue: {
          projectId: signal<string | null>('p-1'),
          isArchived: signal(false),
          can: (permission: string) => permissions.includes(permission),
        },
      },
    ],
  });
  const fixture = TestBed.createComponent(GitConnectionsPage);
  // The load starts from an effect and resolves later, so wait before rendering what it fetched.
  fixture.detectChanges();
  await new Promise((resolve) => setTimeout(resolve));
  fixture.detectChanges();
  return { api, fixture, element: fixture.nativeElement as HTMLElement };
}

describe('GitConnectionsPage', () => {
  afterEach(() => TestBed.resetTestingModule());

  it('lists the connections of the project for a project manager', async () => {
    const { api, element } = await mount();
    expect(api.list).toHaveBeenCalledWith('p-1');
    const items = element.querySelectorAll('[data-testid="git-item"]');
    expect(items).toHaveLength(1);
    expect(items[0].textContent).toContain('API backend');
    expect(items[0].textContent).toContain('GitHub');
  });

  it('shows the empty state with a way to connect a repository', async () => {
    const { element } = await mount({ connections: [] });
    expect(element.querySelector('[data-testid="git-empty"]')).not.toBeNull();
    expect(element.querySelector('[data-testid="git-create-first"]')).not.toBeNull();
    expect(element.querySelector('[data-testid="git-list"]')).toBeNull();
  });

  it('does not load nor offer changes to people who do not manage the project', async () => {
    const { api, element } = await mount({ permissions: ['browse_project'] });
    expect(api.list).not.toHaveBeenCalled();
    expect(element.querySelector('[data-testid="git-not-manager"]')).not.toBeNull();
    expect(element.querySelector('[data-testid="git-new"]')).toBeNull();
  });

  it('asks before deleting a connection', async () => {
    const { api, fixture, element } = await mount();
    element.querySelector<HTMLButtonElement>('[data-testid="git-delete"] button')?.click();
    fixture.detectChanges();
    expect(api.remove).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('API backend');
  });
});
