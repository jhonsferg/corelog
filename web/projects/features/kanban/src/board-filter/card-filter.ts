import { type KanbanCard } from '@corelog/core';

/** What the board filter is looking for. An empty filter shows every card. */
export interface CardFilter {
  /** Looked for in the title and the description, ignoring case and accents. */
  readonly text: string;
  /** A card matches when it has at least one of these labels. Empty means no label filter. */
  readonly labelIds: readonly string[];
  /** `overdue`: not done and due before today. `with`: has a due date. `done`: completed. */
  readonly due: 'all' | 'overdue' | 'with' | 'done';
}

export const EMPTY_CARD_FILTER: CardFilter = { text: '', labelIds: [], due: 'all' };

/** Lower case without accents, so "Descripción" finds "descripcion". */
function normalize(value: string): string {
  return value
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase();
}

/**
 * Whether a card passes the filter. `today` is the calendar day, yyyy-MM-dd, used for overdue cards.
 * Due dates are compared as text, which is correct for yyyy-MM-dd.
 */
export function matchesFilter(card: KanbanCard, filter: CardFilter, today: string): boolean {
  const query = normalize(filter.text.trim());
  if (query !== '') {
    const inTitle = normalize(card.title).includes(query);
    const inDescription = normalize(card.description).includes(query);
    if (!inTitle && !inDescription) return false;
  }

  if (filter.labelIds.length > 0 && !card.labelIds.some((id) => filter.labelIds.includes(id))) {
    return false;
  }

  switch (filter.due) {
    case 'overdue':
      return !card.done && card.dueDate !== null && card.dueDate < today;
    case 'with':
      return card.dueDate !== null;
    case 'done':
      return card.done;
    case 'all':
      return true;
  }
}

/** True when the filter narrows the board in any way. */
export function isFiltering(filter: CardFilter): boolean {
  return filter.text.trim() !== '' || filter.labelIds.length > 0 || filter.due !== 'all';
}
