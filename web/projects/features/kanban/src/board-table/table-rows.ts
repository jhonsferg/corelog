import { type KanbanList, type Language } from '@corelog/core';

/** The columns of the table. Each one can be sorted. */
export type TableColumn = 'title' | 'list' | 'people' | 'labels' | 'due' | 'progress';

export interface TableSort {
  readonly column: TableColumn;
  readonly direction: 'asc' | 'desc';
}

/** One card as a table row, with what the columns show already worked out. */
export interface TableRow {
  readonly id: string;
  readonly title: string;
  readonly listName: string;
  /** Place of the list on the board. The list column sorts by it. */
  readonly listPosition: number;
  /** Place of the row on the board. It is the default order and breaks ties. */
  readonly order: number;
  /** Number of people in charge of the card. */
  readonly assigneeCount: number;
  readonly labelNames: readonly string[];
  /** Calendar day, yyyy-MM-dd, or null. */
  readonly dueDate: string | null;
  readonly done: boolean;
  readonly tasks: number;
  readonly tasksDone: number;
}

type SortValue = string | number | null;

/**
 * One row per card, lists in board order. Labels are named from the board's labels; a label the
 * board no longer has is left out.
 */
export function buildTableRows(
  lists: readonly Pick<KanbanList, 'name' | 'cards'>[],
  labels: readonly { readonly id: string; readonly name: string }[],
): TableRow[] {
  const labelNames = new Map(labels.map((label) => [label.id, label.name]));
  const rows: TableRow[] = [];
  for (const [listPosition, list] of lists.entries()) {
    for (const card of list.cards) {
      rows.push({
        id: card.id,
        title: card.title,
        listName: list.name,
        listPosition,
        order: rows.length,
        assigneeCount: card.assigneeIds.length,
        labelNames: card.labelIds
          .map((id) => labelNames.get(id))
          .filter((name): name is string => name !== undefined),
        dueDate: card.dueDate,
        done: card.done,
        tasks: card.tasks,
        tasksDone: card.tasksDone,
      });
    }
  }
  return rows;
}

/**
 * The rows in the order asked for. `null` keeps the board order. Rows with no value in the sorted
 * column go last whichever way it is sorted. Ties keep the board order.
 */
export function sortRows(
  rows: readonly TableRow[],
  sort: TableSort | null,
  language: Language = 'es',
): TableRow[] {
  const inBoardOrder = [...rows].sort((a, b) => a.order - b.order);
  if (sort === null) return inBoardOrder;
  const column = sort.column;
  const sign = sort.direction === 'asc' ? 1 : -1;
  return inBoardOrder.sort((a, b) => {
    const x = sortValue(a, column);
    const y = sortValue(b, column);
    if (x === null || y === null) return x === y ? 0 : x === null ? 1 : -1;
    return sign * compareValues(x, y, language);
  });
}

/** Clicking a column sorts it ascending; clicking the same column again flips the direction. */
export function nextSort(current: TableSort | null, column: TableColumn): TableSort {
  if (current === null || current.column !== column) return { column, direction: 'asc' };
  return { column, direction: current.direction === 'asc' ? 'desc' : 'asc' };
}

function sortValue(row: TableRow, column: TableColumn): SortValue {
  switch (column) {
    case 'title':
      return row.title;
    case 'list':
      return row.listPosition;
    case 'people':
      return row.assigneeCount;
    case 'labels':
      return row.labelNames.length === 0 ? null : row.labelNames.join(', ');
    case 'due':
      return row.dueDate;
    case 'progress':
      return row.tasks === 0 ? null : row.tasksDone / row.tasks;
  }
}

function compareValues(a: string | number, b: string | number, language: Language): number {
  if (typeof a === 'number' && typeof b === 'number') return a - b;
  return String(a).localeCompare(String(b), language, { numeric: true, sensitivity: 'base' });
}
