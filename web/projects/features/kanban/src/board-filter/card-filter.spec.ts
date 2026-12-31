import { type KanbanCard } from '@corelog/core';

import { EMPTY_CARD_FILTER, type CardFilter, isFiltering, matchesFilter } from './card-filter';

const TODAY = '2026-06-15';

const card = (overrides: Partial<KanbanCard> = {}): KanbanCard => ({
  id: 'c1',
  listId: 'l1',
  title: 'Tarea',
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

const filter = (overrides: Partial<CardFilter> = {}): CardFilter => ({
  ...EMPTY_CARD_FILTER,
  ...overrides,
});

describe('card filter', () => {
  it('shows every card with the empty filter', () => {
    expect(matchesFilter(card(), EMPTY_CARD_FILTER, TODAY)).toBe(true);
    const overdueDone = card({ done: true, dueDate: '2020-01-01' });
    expect(matchesFilter(overdueDone, EMPTY_CARD_FILTER, TODAY)).toBe(true);
  });

  it('finds text in the title or the description, ignoring case and accents', () => {
    const report = card({ title: 'Informe trimestral', description: 'Revisión de Año' });
    expect(matchesFilter(report, filter({ text: 'INFORME' }), TODAY)).toBe(true);
    expect(matchesFilter(report, filter({ text: 'informe' }), TODAY)).toBe(true);
    expect(matchesFilter(report, filter({ text: 'revision' }), TODAY)).toBe(true);
    expect(matchesFilter(report, filter({ text: 'ano' }), TODAY)).toBe(true);
    expect(matchesFilter(report, filter({ text: 'presupuesto' }), TODAY)).toBe(false);
  });

  it('ignores surrounding spaces in the text', () => {
    expect(matchesFilter(card({ title: 'Compras' }), filter({ text: '   ' }), TODAY)).toBe(true);
    expect(matchesFilter(card({ title: 'Compras' }), filter({ text: ' compra ' }), TODAY)).toBe(
      true,
    );
  });

  it('matches a card with any of the selected labels', () => {
    const tagged = card({ labelIds: ['urgente', 'cliente'] });
    expect(matchesFilter(tagged, filter({ labelIds: ['cliente', 'otra'] }), TODAY)).toBe(true);
    expect(matchesFilter(tagged, filter({ labelIds: ['otra'] }), TODAY)).toBe(false);
    expect(matchesFilter(card(), filter({ labelIds: ['urgente'] }), TODAY)).toBe(false);
  });

  it('finds overdue cards: not done and due before today', () => {
    const overdue = filter({ due: 'overdue' });
    expect(matchesFilter(card({ dueDate: '2026-06-14' }), overdue, TODAY)).toBe(true);
    expect(matchesFilter(card({ dueDate: '2026-06-15' }), overdue, TODAY)).toBe(false);
    expect(matchesFilter(card({ dueDate: '2026-06-16' }), overdue, TODAY)).toBe(false);
    expect(matchesFilter(card({ dueDate: '2026-06-01', done: true }), overdue, TODAY)).toBe(false);
    expect(matchesFilter(card({ dueDate: null }), overdue, TODAY)).toBe(false);
  });

  it('finds cards with a due date and completed cards', () => {
    expect(matchesFilter(card({ dueDate: '2026-07-01' }), filter({ due: 'with' }), TODAY)).toBe(
      true,
    );
    expect(matchesFilter(card(), filter({ due: 'with' }), TODAY)).toBe(false);
    expect(matchesFilter(card({ done: true }), filter({ due: 'done' }), TODAY)).toBe(true);
    expect(matchesFilter(card(), filter({ due: 'done' }), TODAY)).toBe(false);
  });

  it('requires every criterion to match together', () => {
    const target = card({ title: 'Pagar factura', labelIds: ['finanzas'], dueDate: '2026-06-01' });
    const combined = filter({ text: 'factura', labelIds: ['finanzas'], due: 'overdue' });
    expect(matchesFilter(target, combined, TODAY)).toBe(true);
    expect(matchesFilter(target, { ...combined, text: 'nomina' }, TODAY)).toBe(false);
    expect(matchesFilter(target, { ...combined, labelIds: ['otra'] }, TODAY)).toBe(false);
    expect(matchesFilter(target, { ...combined, due: 'done' }, TODAY)).toBe(false);
  });

  it('reports whether the filter narrows the board', () => {
    expect(isFiltering(EMPTY_CARD_FILTER)).toBe(false);
    expect(isFiltering(filter({ text: '   ' }))).toBe(false);
    expect(isFiltering(filter({ text: 'a' }))).toBe(true);
    expect(isFiltering(filter({ labelIds: ['x'] }))).toBe(true);
    expect(isFiltering(filter({ due: 'with' }))).toBe(true);
  });
});
