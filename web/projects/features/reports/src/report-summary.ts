import { EMPTY_CELL, formatNumber } from './report-format';

export interface SummaryTile {
  readonly key: string;
  readonly label: string;
  readonly value: string;
  readonly hint?: string;
}

type Format = 'number' | 'percent' | 'days' | 'hours';

interface TileDef {
  readonly key: string;
  readonly label: string;
  readonly format?: Format;
}

const SPRINT_PROGRESS: readonly TileDef[] = [
  { key: 'committed', label: 'Committed' },
  { key: 'scope', label: 'Current scope' },
  { key: 'completed', label: 'Completed' },
  { key: 'remaining', label: 'Remaining' },
  { key: 'scope_change', label: 'Scope change' },
];

const TILES: Readonly<Record<string, readonly TileDef[]>> = {
  burndown: SPRINT_PROGRESS,
  burnup: SPRINT_PROGRESS,
  velocity: [
    { key: 'sprints', label: 'Sprints' },
    { key: 'average_committed', label: 'Average committed' },
    { key: 'average_completed', label: 'Average completed' },
    { key: 'commitment_ratio', label: 'Completion', format: 'percent' },
  ],
  'cumulative-flow': [
    { key: 'todo', label: 'To Do' },
    { key: 'in_progress', label: 'In Progress' },
    { key: 'done', label: 'Done' },
    { key: 'total', label: 'Total' },
    { key: 'average_in_progress', label: 'In progress (average)' },
  ],
  control: [
    { key: 'count', label: 'Resolved issues' },
    { key: 'average_days', label: 'Average', format: 'days' },
    { key: 'median_days', label: 'Median', format: 'days' },
    { key: 'p85_days', label: '85th percentile', format: 'days' },
    { key: 'std_dev_days', label: 'Standard deviation', format: 'days' },
  ],
  'created-vs-resolved': [
    { key: 'created', label: 'Created' },
    { key: 'resolved', label: 'Resolved' },
    { key: 'net', label: 'Net' },
  ],
  'resolution-time': [
    { key: 'count', label: 'Resolved issues' },
    { key: 'average_days', label: 'Average', format: 'days' },
    { key: 'median_days', label: 'Median', format: 'days' },
    { key: 'p90_days', label: '90th percentile', format: 'days' },
  ],
  'time-tracking': [
    { key: 'estimate_hours', label: 'Estimated', format: 'hours' },
    { key: 'spent_hours', label: 'Spent', format: 'hours' },
    { key: 'accuracy_percent', label: 'Accuracy', format: 'percent' },
    { key: 'entries', label: 'Entries' },
    { key: 'users', label: 'People' },
  ],
  workload: [
    { key: 'open', label: 'Open issues' },
    { key: 'unassigned', label: 'Unassigned' },
    { key: 'remaining_hours', label: 'Remaining estimate', format: 'hours' },
    { key: 'assignees', label: 'People' },
  ],
  version: [
    { key: 'total', label: 'Issues' },
    { key: 'done', label: 'Done' },
    { key: 'in_progress', label: 'In Progress' },
    { key: 'todo', label: 'To Do' },
    { key: 'percent_done', label: 'Progress', format: 'percent' },
    { key: 'days_to_release', label: 'Days to release', format: 'days' },
  ],
  'sprint-report': [
    { key: 'committed', label: 'Committed' },
    { key: 'completed', label: 'Completed' },
    { key: 'incomplete', label: 'Incomplete' },
    { key: 'added', label: 'Added' },
    { key: 'removed', label: 'Removed' },
    { key: 'completion_percent', label: 'Completion', format: 'percent' },
  ],
};

function formatValue(value: unknown, format: Format | undefined): string {
  if (typeof value !== 'number') return EMPTY_CELL;
  const text = formatNumber(value);
  switch (format) {
    case 'percent':
      return `${text} %`;
    case 'days':
      return `${text} ${Math.abs(value) === 1 ? 'day' : 'days'}`;
    case 'hours':
      return `${text} h`;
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
): SummaryTile[] {
  const unit =
    summary['metric'] === 'issues'
      ? 'issues'
      : summary['metric'] === 'points'
        ? 'points'
        : undefined;
  return (TILES[kind] ?? [])
    .filter((def) => def.key in summary)
    .map((def) => ({
      key: def.key,
      label: def.label,
      value: formatValue(summary[def.key], def.format),
      hint: kind === 'burndown' || kind === 'burnup' ? unit : undefined,
    }));
}
