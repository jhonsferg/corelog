import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import {
  KanbanApiService,
  KanbanBoardContent,
  KanbanCard,
  NotificationService,
  OrganizationApiService,
  TeamApiService,
} from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CardProperties } from './card-properties';

const board: KanbanBoardContent = {
  id: 'b1',
  organizationId: 'o1',
  name: 'Roadmap',
  description: '',
  visibility: 'private',
  background: 'blue',
  role: 'editor',
  archived: false,
  version: 1,
  lists: [],
  labels: [
    { id: 'red', name: 'Urgente', color: 'red' },
    { id: 'blue', name: 'Backend', color: 'blue' },
  ],
};

const card: KanbanCard = {
  id: 'c1',
  listId: 'l1',
  title: 'Login',
  description: '',
  archived: false,
  version: 1,
  dueDate: null,
  done: false,
  labelIds: ['red'],
  assigneeIds: [],
  tasks: 0,
  tasksDone: 0,
  commentCount: 0,
  files: 0,
};

@Component({
  imports: [CardProperties],
  template: `<app-card-properties
    [board]="board()"
    [card]="card()"
    [editable]="editable()"
    (changed)="changed = changed + 1"
  />`,
})
class Host {
  readonly board = signal(board);
  readonly card = signal(card);
  readonly editable = signal(true);
  changed = 0;
}

describe('CardProperties', () => {
  let deleteLabel: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<Host>;
  let el: HTMLElement;

  function deleteButton(labelName: string): HTMLButtonElement {
    return el.querySelector<HTMLButtonElement>(
      `button[aria-label="Borrar la etiqueta ${labelName} del tablero"]`,
    )!;
  }

  function dialogButton(name: string): HTMLButtonElement | undefined {
    return Array.from(document.querySelectorAll<HTMLButtonElement>('[role="dialog"] button')).find(
      (button) => button.textContent?.trim() === name,
    );
  }

  beforeEach(() => {
    deleteLabel = vi.fn((..._args: unknown[]) => of(null));
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        {
          provide: KanbanApiService,
          useValue: {
            deleteLabel,
            listMembers: () => of([]),
            listTeams: () => of([]),
            setCardLabels: vi.fn(() => of(null)),
          },
        },
        { provide: OrganizationApiService, useValue: { listMembers: () => of([]) } },
        {
          provide: TeamApiService,
          useValue: { listMembers: () => of([]), listOrganizationPeople: () => of([]) },
        },
        { provide: NotificationService, useValue: { error: vi.fn() } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    el = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('asks for confirmation before removing a label from the board', () => {
    deleteButton('Urgente').click();
    fixture.detectChanges();

    expect(deleteLabel).not.toHaveBeenCalled();
    const description = document.querySelector('[role="dialog"]')?.textContent ?? '';
    expect(description).toContain('Se quitará «Urgente» de todas las tarjetas del tablero');
  });

  it('deletes the label only after the user confirms', () => {
    deleteButton('Urgente').click();
    fixture.detectChanges();

    dialogButton('Eliminar')!.click();
    fixture.detectChanges();

    expect(deleteLabel).toHaveBeenCalledWith('red');
    expect(fixture.componentInstance.changed).toBe(1);
  });

  it('keeps the label when the user cancels', () => {
    deleteButton('Urgente').click();
    fixture.detectChanges();

    dialogButton('Cancelar')!.click();
    fixture.detectChanges();

    expect(deleteLabel).not.toHaveBeenCalled();
    expect(el.textContent).toContain('Urgente');
  });

  it('hides the label delete controls when the card is read-only', () => {
    fixture.componentInstance.editable.set(false);
    fixture.detectChanges();

    expect(
      el.querySelector('button[aria-label="Borrar la etiqueta Urgente del tablero"]'),
    ).toBeNull();
  });
});
