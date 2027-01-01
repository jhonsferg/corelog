import { EMPTY_CELL, formatNumber, type ReportFormat } from './report-format';
import type { REPORT_SUMMARY_MESSAGES } from './report-summary.messages';

/** The texts of the summary tiles in one language. */
export type ReportSummaryTexts = (typeof REPORT_SUMMARY_MESSAGES)['es'];

export interface SummaryTile {
  readonly key: string;
  readonly label: string;
  readonly value: string;
  readonly hint?: string;
}

type Format = 'number' | 'percent' | 'days' | 'hours';
type TileLabel = keyof ReportSummaryTexts['tiles'];

interface TileDef {
  readonly key: string;
  readonly label: TileLabel;
  readonly format?: Format;
}

const SPRINT_PROGRESS: readonly TileDef[] = [
  { key: 'committed', label: 'committed' },
  { key: 'scope', label: 'scope' },
  { key: 'completed', label: 'completed' },
  { key: 'remaining', label: 'remaining' },
  { key: 'scope_change', label: 'scopeChange' },
];

const TILES: Readonly<Record<string, readonly TileDef[]>> = {
  burndown: SPRINT_PROGRESS,
  burnup: SPRINT_PROGRESS,
  velocity: [
    { key: 'sprints', label: 'sprints' },
    { key: 'average_committed', label: 'averageCommitted' },
    { key: 'average_completed', label: 'averageCompleted' },
    { key: 'commitment_ratio', label: 'commitmentRatio', format: 'percent' },
  ],
  'cumulative-flow': [
    { key: 'todo', label: 'todo' },
    { key: 'in_progress', label: 'inProgress' },
    { key: 'done', label: 'done' },
    { key: 'total', label: 'total' },
    { key: 'average_in_progress', label: 'averageInProgress' },
  ],
  control: [
    { key: 'count', label: 'resolvedCount' },
    { key: 'average_days', label: 'average', format: 'days' },
    { key: 'median_days', label: 'median', format: 'days' },
    { key: 'p85_days', label: 'p85', format: 'days' },
    { key: 'std_dev_days', label: 'stdDev', format: 'days' },
  ],
  'created-vs-resolved': [
    { key: 'created', label: 'created' },
    { key: 'resolved', label: 'resolved' },
    { key: 'net', label: 'net' },
  ],
  'resolution-time': [
    { key: 'count', label: 'resolvedCount' },
    { key: 'average_days', label: 'average', format: 'days' },
    { key: 'median_days', label: 'median', format: 'days' },
    { key: 'p90_days', label: 'p90', format: 'days' },
  ],
  'time-tracking': [
    { key: 'estimate_hours', label: 'estimate', format: 'hours' },
    { key: 'spent_hours', label: 'spent', format: 'hours' },
    { key: 'accuracy_percent', label: 'accuracy', format: 'percent' },
    { key: 'entries', label: 'entries' },
    { key: 'users', label: 'people' },
  ],
  workload: [
    { key: 'open', label: 'openIssues' },
    { key: 'unassigned', label: 'unassigned' },
    { key: 'remaining_hours', label: 'remainingEstimate', format: 'hours' },
    { key: 'assignees', label: 'people' },
  ],
  version: [
    { key: 'total', label: 'issues' },
    { key: 'done', label: 'versionDone' },
    { key: 'in_progress', label: 'inProgress' },
    { key: 'todo', label: 'todo' },
    { key: 'percent_done', label: 'percentDone', format: 'percent' },
    { key: 'days_to_release', label: 'daysToRelease', format: 'days' },
  ],
  'sprint-report': [
    { key: 'committed', label: 'committed' },
    { key: 'completed', label: 'completed' },
    { key: 'incomplete', label: 'incomplete' },
    { key: 'added', label: 'added' },
    { key: 'removed', label: 'removed' },
    { key: 'completion_percent', label: 'commitmentRatio', format: 'percent' },
  ],
};

function formatValue(
  value: unknown,
  format: Format | undefined,
  texts: ReportSummaryTexts,
  reportFormat: ReportFormat,
): string {
  if (typeof value !== 'number') return EMPTY_CELL;
  const text = formatNumber(value, reportFormat);
  switch (format) {
    case 'percent':
      return reportFormat.percent(text);
    case 'days':
      return `${text} ${Math.abs(value) === 1 ? texts.dayOne : texts.dayMany}`;
    case 'hours':
      return `${text} ${texts.hours}`;
    default:
      return text;
  }
}

/** Name of the sprint or version the report is about, when the summary names one. */
export function summarySubject(summary: Readonly<Record<string, unknown>>): string | null {
  for (const key of ['sprint', 'version']) {
    const value = summary[key];
    if (value && typeof value === 'object' && 'name' in value) return String(value.name);
  }
  return null;
}

/** The summary of a report as stat tiles: label, formatted value and, for sprint progress, the unit. */
export function summaryTiles(
  kind: string,
  summary: Readonly<Record<string, unknown>>,
  texts: ReportSummaryTexts,
  format: ReportFormat,
): SummaryTile[] {
  const unit =
    summary['metric'] === 'issues'
      ? texts.units.issues
      : summary['metric'] === 'points'
        ? texts.units.points
        : undefined;
  return (TILES[kind] ?? [])
    .filter((def) => def.key in summary)
    .map((def) => ({
      key: def.key,
      label: texts.tiles[def.label],
      value: formatValue(summary[def.key], def.format, texts, format),
      hint: kind === 'burndown' || kind === 'burnup' ? unit : undefined,
    }));
}
