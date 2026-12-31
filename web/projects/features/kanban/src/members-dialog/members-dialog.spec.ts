import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import {
  KanbanApiService,
  KanbanBoard,
  KanbanRole,
  KanbanTeam,
  NotificationService,
  OrganizationApiService,
  TeamApiService,
} from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { MembersDialog } from './members-dialog';

function board(role: KanbanRole): KanbanBoard {
  return {
    id: 'b1',
    organizationId: 'o1',
    name: 'Ventas',
    description: '',
    visibility: 'private',
    background: 'blue',
    role,
    archived: false,
    version: 1,
  };
}

const sales: KanbanTeam = { teamId: 't1', name: 'Ventas', role: 'editor', memberCount: 3 };

@Component({
  imports: [MembersDialog],
  template: `<app-members-dialog
    [open]="true"
    [board]="board()"
    (changed)="changed = changed + 1"
  />`,
})
class Host {
  readonly board = signal<KanbanBoard>(board('owner'));
  changed = 0;
}

describe('MembersDialog', () => {
  let removeTeam: ReturnType<typeof vi.fn>;
  let setTeam: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<Host>;

  function button(ariaLabel: string): HTMLButtonElement | null {
    return document.querySelector<HTMLButtonElement>(`button[aria-label="${ariaLabel}"]`);
  }

  function text(): string {
    return document.body.textContent ?? '';
  }

  beforeEach(() => {
    removeTeam = vi.fn((..._args: unknown[]) => of(undefined));
    setTeam = vi.fn((..._args: unknown[]) => of(undefined));
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        {
          provide: KanbanApiService,
          useValue: {
            listMembers: () => of([{ userId: 'u1', name: 'Ana', role: 'commenter' }]),
            listTeams: () => of([sales]),
            setTeam,
            removeTeam,
            setMember: vi.fn(() => of(undefined)),
            removeMember: vi.fn(() => of(undefined)),
          },
        },
        { provide: OrganizationApiService, useValue: { listMembers: () => of([]) } },
        { provide: TeamApiService, useValue: { list: () => of([]) } },
        { provide: NotificationService, useValue: { error: vi.fn() } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('shows the teams of the board with their member count and role', () => {
    expect(text()).toContain('Ventas');
    expect(text()).toContain('(3)');
  });

  it('lets an owner take a team off the board', () => {
    button('Quitar el equipo Ventas')!.click();
    fixture.detectChanges();

    expect(removeTeam).toHaveBeenCalledWith('b1', 't1');
    expect(fixture.componentInstance.changed).toBe(1);
  });

  it('keeps the add controls disabled until someone is picked, and sends nothing before', () => {
    const adds = Array.from(document.querySelectorAll<HTMLButtonElement>('button')).filter(
      (candidate) => candidate.textContent?.trim() === 'Añadir',
    );
    expect(adds).toHaveLength(2);
    expect(adds.every((add) => add.disabled)).toBe(true);
    expect(setTeam).not.toHaveBeenCalled();
  });

  it('shows team and person roles as read-only labels to a commenter', () => {
    fixture.componentInstance.board.set(board('commenter'));
    fixture.detectChanges();

    expect(button('Quitar el equipo Ventas')).toBeNull();
    expect(button('Quitar a Ana')).toBeNull();
    expect(text()).toContain('Editor');
    expect(text()).toContain('Comentarista');
    expect(document.querySelector('[aria-label="Equipo"]')).toBeNull();
  });

  it('says when no team has a role on the board', () => {
    TestBed.resetTestingModule();
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        {
          provide: KanbanApiService,
          useValue: {
            listMembers: () => of([]),
            listTeams: () => of([]),
            setTeam,
            removeTeam,
            setMember: vi.fn(() => of(undefined)),
            removeMember: vi.fn(() => of(undefined)),
          },
        },
        { provide: OrganizationApiService, useValue: { listMembers: () => of([]) } },
        { provide: TeamApiService, useValue: { list: () => of([]) } },
        { provide: NotificationService, useValue: { error: vi.fn() } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    fixture.detectChanges();

    expect(text()).toContain('Ningún equipo tiene un rol en este tablero.');
  });
});
