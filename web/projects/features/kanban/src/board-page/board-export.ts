import { type DocumentTable } from '@corelog/core';

/** Limits of the documents API (openapi.yaml, DocumentGenerateRequest): runes per cell and rows. */
export const MAX_CELL_RUNES = 500;
export const MAX_ROWS = 5000;

/** Columns of the exported table, one row per card. */
export const BOARD_EXPORT_COLUMNS: readonly string[] = ['Lista', 'Tarjeta', 'Vence', 'Etiquetas'];

export interface BoardExportLabel {
  readonly id: string;
  readonly name: string;
}

export interface BoardExportCard {
  readonly title: string;
  /** Calendar day, yyyy-MM-dd, or null. */
  readonly dueDate: string | null;
  readonly labelIds: readonly string[];
}

export interface BoardExportList {
  readonly name: string;
  readonly cards: readonly BoardExportCard[];
}

export interface BoardExportInput {
  readonly name: string;
  readonly lists: readonly BoardExportList[];
  readonly labels: readonly BoardExportLabel[];
}

export interface BoardExportResult {
  readonly table: DocumentTable;
  /** Cards left out because the file would go over MAX_ROWS. */
  readonly omitted: number;
}

/** Cuts a text to the rune limit of the API. Counts code points, as the server does. */
export function fitCell(value: string): string {
  const runes = Array.from(value);
  return runes.length > MAX_CELL_RUNES ? runes.slice(0, MAX_CELL_RUNES).join('') : value;
}

/** yyyy-MM-dd becomes dd/MM/yyyy; any other value is returned as it is. */
export function formatDueDate(dueDate: string | null): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(dueDate ?? '');
  return match ? `${match[3]}/${match[2]}/${match[1]}` : (dueDate ?? '');
}

/**
 * The board as a table: one row per card, lists in order. Only what the board already holds goes
 * in, so members are left out: the board carries their ids, not their names.
 */
export function buildBoardExport(input: BoardExportInput): BoardExportResult {
  const labelNames = new Map(input.labels.map((label) => [label.id, label.name]));
  const cards = input.lists.flatMap((list) =>
    list.cards.map((card) => [
      fitCell(list.name),
      fitCell(card.title),
      formatDueDate(card.dueDate),
      fitCell(
        card.labelIds
          .map((id) => labelNames.get(id))
          .filter((name): name is string => name !== undefined)
          .join(', '),
      ),
    ]),
  );
  return {
    table: {
      title: fitCell(input.name),
      columns: BOARD_EXPORT_COLUMNS,
      rows: cards.slice(0, MAX_ROWS),
    },
    omitted: Math.max(0, cards.length - MAX_ROWS),
  };
}
