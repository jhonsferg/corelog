import { type KanbanCard, type KanbanList } from '@corelog/core';
import { describe, expect, it } from 'vitest';

import { buildTableRows, nextSort, sortRows, type TableRow, type TableSort } from './table-rows';

const card = (id: string, overrides: Partial<KanbanCard> = {}): KanbanCard => ({
  id,
  listId: 'l1',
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

const labels = [
  { id: 'red', name: 'Urgente' },
  { id: 'blue', name: 'Backend' },
];

const lists: Pick<KanbanList, 'name' | 'cards'>[] = [
  {
    name: 'Por hacer',
    cards: [
      card('Comprar', { dueDate: '2026-07-02', labelIds: ['red', 'gone'], assigneeIds: ['u1'] }),
      card('Adjuntar', { dueDate: '2026-06-01', tasks: 4, tasksDone: 1 }),
    ],
  },
  {
    name: 'Hecho',
    cards: [card('Pagar', { done: true, labelIds: ['blue'], tasks: 2, tasksDone: 2 })],
  },
];

const ids = (rows: readonly TableRow[]): string[] => rows.map((row) => row.id);

describe('table rows', () => {
  it('builds one row per card in board order, with the list and the label names', () => {
    const rows = buildTableRows(lists, labels);
    expect(ids(rows)).toEqual(['Comprar', 'Adjuntar', 'Pagar']);
    expect(rows[0]).toMatchObject({
      listName: 'Por hacer',
      listPosition: 0,
      assigneeCount: 1,
      labelNames: ['Urgente'],
      dueDate: '2026-07-02',
    });
    expect(rows[2]).toMatchObject({ listName: 'Hecho', listPosition: 1, done: true });
  });

  it('leaves out labels the board does not have', () => {
    const rows = buildTableRows(lists, labels);
    expect(rows[0].labelNames).toEqual(['Urgente']);
  });

  it('keeps the board order without a sort', () => {
    const rows = buildTableRows(lists, labels);
    expect(ids(sortRows(rows, null))).toEqual(['Comprar', 'Adjuntar', 'Pagar']);
  });

  it('sorts titles in both directions, ignoring case and accents', () => {
    const rows = buildTableRows(
      [{ name: 'L', cards: [card('pagar'), card('Ábaco'), card('comprar')] }],
      labels,
    );
    const asc: TableSort = { column: 'title', direction: 'asc' };
    const desc: TableSort = { column: 'title', direction: 'desc' };
    expect(ids(sortRows(rows, asc))).toEqual(['Ábaco', 'comprar', 'pagar']);
    expect(ids(sortRows(rows, desc))).toEqual(['pagar', 'comprar', 'Ábaco']);
  });

  it('sorts due dates as calendar days and puts cards without a date last', () => {
    const rows = buildTableRows(lists, labels);
    const sort = (direction: 'asc' | 'desc') => ({ column: 'due' as const, direction });
    expect(ids(sortRows(rows, sort('asc')))).toEqual(['Adjuntar', 'Comprar', 'Pagar']);
    expect(ids(sortRows(rows, sort('desc')))).toEqual(['Comprar', 'Adjuntar', 'Pagar']);
  });

  it('sorts by list position and by number of people in charge', () => {
    const rows = buildTableRows(lists, labels);
    expect(ids(sortRows(rows, { column: 'list', direction: 'desc' }))).toEqual([
      'Pagar',
      'Comprar',
      'Adjuntar',
    ]);
    expect(ids(sortRows(rows, { column: 'people', direction: 'desc' }))).toEqual([
      'Comprar',
      'Adjuntar',
      'Pagar',
    ]);
  });

  it('sorts progress by the share of tasks done, with cards without tasks last', () => {
    const rows = buildTableRows(lists, labels);
    expect(ids(sortRows(rows, { column: 'progress', direction: 'asc' }))).toEqual([
      'Adjuntar',
      'Pagar',
      'Comprar',
    ]);
  });

  it('sorts labels by their names and puts cards without labels last', () => {
    const rows = buildTableRows(lists, labels);
    expect(ids(sortRows(rows, { column: 'labels', direction: 'asc' }))).toEqual([
      'Pagar',
      'Comprar',
      'Adjuntar',
    ]);
  });

  it('starts a new column ascending and flips the direction of the same one', () => {
    expect(nextSort(null, 'due')).toEqual({ column: 'due', direction: 'asc' });
    expect(nextSort({ column: 'due', direction: 'asc' }, 'due')).toEqual({
      column: 'due',
      direction: 'desc',
    });
    expect(nextSort({ column: 'due', direction: 'desc' }, 'due')).toEqual({
      column: 'due',
      direction: 'asc',
    });
    expect(nextSort({ column: 'due', direction: 'desc' }, 'title')).toEqual({
      column: 'title',
      direction: 'asc',
    });
  });
});
