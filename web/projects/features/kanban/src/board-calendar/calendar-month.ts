import { type KanbanCard } from '@corelog/core';

/** A month of the calendar. `month` runs from 1 (January) to 12. */
export interface YearMonth {
  readonly year: number;
  readonly month: number;
}

/**
 * One cell of the month grid. `date` is the calendar day, yyyy-MM-dd. Dates are computed in UTC
 * from whole numbers, so no time zone can move a day.
 */
export interface CalendarDay {
  readonly date: string;
  readonly day: number;
  /** False for the days before or after the month that fill the first and last weeks. */
  readonly inMonth: boolean;
}

const MONTHS = [
  'Enero',
  'Febrero',
  'Marzo',
  'Abril',
  'Mayo',
  'Junio',
  'Julio',
  'Agosto',
  'Septiembre',
  'Octubre',
  'Noviembre',
  'Diciembre',
];

/** Weekday names, Monday first, as the grid shows them. */
export const WEEKDAYS: readonly string[] = ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'];

const GRID_DAYS = 42;

/** The month of a yyyy-MM-dd day. */
export function yearMonthOf(iso: string): YearMonth {
  const [year, month] = iso.split('-').map(Number);
  return { year, month };
}

/** The month `steps` months away; negative steps go back. */
export function shiftMonth(ym: YearMonth, steps: number): YearMonth {
  const index = ym.year * 12 + (ym.month - 1) + steps;
  return { year: Math.floor(index / 12), month: (((index % 12) + 12) % 12) + 1 };
}

/** The title of a month in Spanish, for example "Junio 2026". */
export function monthTitle(ym: YearMonth): string {
  return `${MONTHS[ym.month - 1]} ${ym.year}`;
}

/**
 * The six weeks shown for a month, Monday first, with the days of the neighbouring months that
 * fill the first and last weeks. Six weeks keep the grid the same height in every month.
 */
export function monthGrid(ym: YearMonth): CalendarDay[] {
  const first = new Date(Date.UTC(ym.year, ym.month - 1, 1));
  const offset = (first.getUTCDay() + 6) % 7;
  return Array.from({ length: GRID_DAYS }, (_, index) => {
    const date = new Date(Date.UTC(ym.year, ym.month - 1, 1 - offset + index));
    return {
      date: isoOfUtc(date),
      day: date.getUTCDate(),
      inMonth: date.getUTCMonth() === ym.month - 1,
    };
  });
}

/** Cards grouped by the day they are due. Cards without a due date are left out. */
export function groupByDueDate(
  cards: readonly KanbanCard[],
): ReadonlyMap<string, readonly KanbanCard[]> {
  const groups = new Map<string, KanbanCard[]>();
  for (const card of cards) {
    if (card.dueDate === null) continue;
    const day = groups.get(card.dueDate);
    if (day) day.push(card);
    else groups.set(card.dueDate, [card]);
  }
  return groups;
}

/** How many cards have no due date. */
export function countUndated(cards: readonly KanbanCard[]): number {
  return cards.filter((card) => card.dueDate === null).length;
}

function isoOfUtc(date: Date): string {
  const year = String(date.getUTCFullYear()).padStart(4, '0');
  const month = String(date.getUTCMonth() + 1).padStart(2, '0');
  const day = String(date.getUTCDate()).padStart(2, '0');
  return `${year}-${month}-${day}`;
}
