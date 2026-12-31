import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { type KanbanCard, type KanbanList } from '@corelog/core';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { BoardTable } from './board-table';

const card = (id: string, overrides: Partial<KanbanCard> = {}): KanbanCard => ({
  id,
  listId: 'a',
  title: id,
  description: '',
  archived: false,
  version: 1,
  dueDate: null,
  done: false,
  labelIds: [],
  assigneeIds: [],
  tasks: 0,
  tasksDone: 0,
  commentCount: 0,
  files: 0,
  ...overrides,
});

const BOARD_LISTS: readonly KanbanList[] = [
  {
    id: 'a',
    name: 'Por hacer',
    archived: false,
    cards: [
      card('c1', { title: 'Pagar factura', dueDate: '2026-06-01', labelIds: ['red'] }),
      card('c2', { title: 'Adjuntar', assigneeIds: ['u1', 'u2'], tasks: 2, tasksDone: 1 }),
    ],
  },
  {
    id: 'b',
    name: 'Hecho',
    archived: false,
    cards: [card('c3', { title: 'Comprar', done: true, dueDate: '2026-07-01' })],
  },
];

@Component({
  imports: [BoardTable],
  template: `<app-board-table
    [lists]="lists()"
    [labels]="labels"
    (opened)="opened.push($event)"
  />`,
})
class Host {
  readonly lists = signal<readonly KanbanList[]>(BOARD_LISTS);
  readonly labels = [{ id: 'red', name: 'Urgente' }];
  readonly opened: string[] = [];
}

describe('BoardTable', () => {
  let fixture: ComponentFixture<Host>;

  const element = (): HTMLElement => fixture.nativeElement as HTMLElement;

  const titles = (): string[] =>
    Array.from(element().querySelectorAll<HTMLButtonElement>('.board-table__title')).map(
      (button) => button.textContent?.trim() ?? '',
    );

  const rows = (): HTMLTableRowElement[] =>
    Array.from(element().querySelectorAll<HTMLTableRowElement>('tbody tr.board-table__row'));

  const cellsOf = (index: number): HTMLTableCellElement[] =>
    Array.from(rows()[index]?.querySelectorAll<HTMLTableCellElement>('td') ?? []);

  const head = (label: string): HTMLButtonElement => {
    const found = Array.from(
      element().querySelectorAll<HTMLButtonElement>('.board-table__sort'),
    ).find((button) => button.textContent?.trim() === label);
    if (!found) throw new Error(`No column named ${label}`);
    return found;
  };

  const ariaSort = (label: string): string | null =>
    head(label).closest('th')?.getAttribute('aria-sort') ?? null;

  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 5, 15, 12));
    TestBed.configureTestingModule({ imports: [Host] });
    fixture = TestBed.createComponent(Host);
    fixture.detectChanges();
  });

  afterEach(() => {
    vi.useRealTimers();
    TestBed.resetTestingModule();
  });

  it('shows one row per card in board order, with its list, labels and due date', () => {
    expect(titles()).toEqual(['Pagar factura', 'Adjuntar', 'Comprar']);
    expect(cellsOf(0)[1].textContent?.trim()).toBe('Por hacer');
    expect(cellsOf(0)[3].textContent?.trim()).toBe('Urgente');
    expect(cellsOf(0)[4].textContent?.trim()).toBe('01/06/2026');
    expect(cellsOf(2)[1].textContent?.trim()).toBe('Hecho');
  });

  it('shows the people in charge and the task progress of each card', () => {
    expect(cellsOf(1)[2].textContent?.trim()).toBe('2');
    expect(cellsOf(1)[5].textContent?.trim()).toBe('1/2');
    expect(cellsOf(0)[5].textContent?.trim()).toBe('Sin tareas');
    expect(cellsOf(1)[4].textContent?.trim()).toBe('Sin fecha');
  });

  it('marks an overdue due date that is not done', () => {
    expect(cellsOf(0)[4].classList.contains('board-table__cell--overdue')).toBe(true);
    expect(cellsOf(2)[4].classList.contains('board-table__cell--overdue')).toBe(false);
  });

  it('sorts by a column on click, and flips the direction on the next click', () => {
    head('Tarjeta').click();
    fixture.detectChanges();
    expect(titles()).toEqual(['Adjuntar', 'Comprar', 'Pagar factura']);
    expect(ariaSort('Tarjeta')).toBe('ascending');
    expect(ariaSort('Vence')).toBe('none');

    head('Tarjeta').click();
    fixture.detectChanges();
    expect(titles()).toEqual(['Pagar factura', 'Comprar', 'Adjuntar']);
    expect(ariaSort('Tarjeta')).toBe('descending');
  });

  it('puts cards without a due date last when sorting by due date', () => {
    head('Vence').click();
    fixture.detectChanges();
    expect(titles()).toEqual(['Pagar factura', 'Comprar', 'Adjuntar']);
  });

  it('opens the card from its title button or from anywhere on its row', () => {
    const buttons = Array.from(
      element().querySelectorAll<HTMLButtonElement>('.board-table__title'),
    );
    buttons[1].click();
    expect(fixture.componentInstance.opened).toEqual(['c2']);

    rows()[2].click();
    expect(fixture.componentInstance.opened).toEqual(['c2', 'c3']);
  });

  it('says so when no card is left to show', () => {
    fixture.componentInstance.lists.set([]);
    fixture.detectChanges();
    expect(rows()).toHaveLength(0);
    expect(element().textContent).toContain('No hay tarjetas que mostrar.');
  });
});
