import { computed, inject, type Signal } from '@angular/core';
import {
  injectMessages,
  LanguageService,
  type ReportCell,
  type ReportColumn,
  type ReportColumnType,
} from '@corelog/core';

import { REPORT_FORMAT_MESSAGES } from './report-format.messages';

export const EMPTY_CELL = '–';

/** How values read in the current language: number separators, date order and the words. */
export interface ReportFormat {
  readonly locale: string;
  readonly yes: string;
  readonly no: string;
  readonly percent: (text: string) => string;
  readonly date: (year: string, month: string, day: string) => string;
}

const ISO_DATE = /^(\d{4})-(\d{2})-(\d{2})/;
const ISO_DAY = /^\d{4}-\d{2}-\d{2}$/;
const numberFormats = new Map<string, Intl.NumberFormat>();

/** The report format in the current language; call it in an injection context. */
export function injectReportFormat(): Signal<ReportFormat> {
  const texts = injectMessages(REPORT_FORMAT_MESSAGES);
  const language = inject(LanguageService).language;
  return computed(() => ({
    ...texts(),
    locale: language() === 'en' ? 'en-US' : 'es-ES',
  }));
}

/** A date (`AAAA-MM-DD`, with or without time) in the format of the language; other text is kept. */
export function formatDate(value: string, format: ReportFormat): string {
  const match = ISO_DATE.exec(value);
  return match ? format.date(match[1], match[2], match[3]) : value;
}

export function formatNumber(value: number, format: ReportFormat): string {
  let numberFormat = numberFormats.get(format.locale);
  if (!numberFormat) {
    numberFormat = new Intl.NumberFormat(format.locale, { maximumFractionDigits: 2 });
    numberFormats.set(format.locale, numberFormat);
  }
  return numberFormat.format(value);
}

/** Text of a table cell by column type: dates as dates, numbers with the separators of the language. */
export function formatCell(
  value: ReportCell | undefined,
  type: ReportColumnType,
  format: ReportFormat,
): string {
  if (value === null || value === undefined || value === '') return EMPTY_CELL;
  if (typeof value === 'boolean') return value ? format.yes : format.no;
  if (type === 'date') return formatDate(String(value), format);
  if (type === 'number' || type === 'percent') {
    const numeric = typeof value === 'number' ? value : Number(value);
    if (Number.isNaN(numeric)) return String(value);
    const text = formatNumber(numeric, format);
    return type === 'percent' ? format.percent(text) : text;
  }
  // Period labels of a text column (a day) read like the date columns.
  return ISO_DAY.test(String(value))
    ? formatDate(String(value), format)
    : String(value);
}

export type SortDirection = 'asc' | 'desc';

function isEmpty(value: ReportCell | undefined): boolean {
  return value === null || value === undefined || value === '';
}

function compare(a: ReportCell, b: ReportCell, type: ReportColumnType, locale: string): number {
  if (type === 'number' || type === 'percent') return Number(a) - Number(b);
  return String(a).localeCompare(String(b), locale, { numeric: true, sensitivity: 'base' });
}

/** Rows ordered by one column; empty cells always go last. The input is not modified. */
export function sortRows(
  rows: readonly (readonly ReportCell[])[],
  columnIndex: number,
  column: ReportColumn,
  direction: SortDirection,
  format: ReportFormat,
): (readonly ReportCell[])[] {
  const sign = direction === 'asc' ? 1 : -1;
  return [...rows].sort((a, b) => {
    const left = a[columnIndex];
    const right = b[columnIndex];
    if (isEmpty(left) || isEmpty(right)) {
      return isEmpty(left) === isEmpty(right) ? 0 : isEmpty(left) ? 1 : -1;
    }
    return sign * compare(left, right, column.type, format.locale);
  });
}
