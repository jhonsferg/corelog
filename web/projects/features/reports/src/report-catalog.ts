import type { ReportKind } from '@corelog/core';

export type ReportGroupId = 'agile' | 'flow' | 'versions' | 'other';

export interface ReportMeta {
  readonly kind: ReportKind;
  /** Short name, used while the catalog of the server is not available. */
  readonly title: string;
  readonly description: string;
  /** PrimeIcons class of the card icon. */
  readonly icon: string;
}

export interface ReportGroup {
  readonly id: ReportGroupId;
  readonly title: string;
  readonly kinds: readonly ReportKind[];
}

export const REPORT_META: Readonly<Record<ReportKind, ReportMeta>> = {
  burndown: {
    kind: 'burndown',
    title: 'Sprint burndown',
    description: 'Remaining work day by day against the ideal line.',
    icon: 'pi pi-chart-line',
  },
  burnup: {
    kind: 'burnup',
    title: 'Sprint burnup',
    description: 'Total scope and completed work day by day.',
    icon: 'pi pi-arrow-up-right',
  },
  velocity: {
    kind: 'velocity',
    title: 'Velocity',
    description: 'Committed and completed points in the last sprints.',
    icon: 'pi pi-gauge',
  },
  'cumulative-flow': {
    kind: 'cumulative-flow',
    title: 'Cumulative flow',
    description: 'Issues by status category and day.',
    icon: 'pi pi-chart-bar',
  },
  'sprint-report': {
    kind: 'sprint-report',
    title: 'Sprint summary',
    description: 'Committed, completed, added and removed in a sprint.',
    icon: 'pi pi-flag',
  },
  control: {
    kind: 'control',
    title: 'Control chart',
    description: 'Cycle time of resolved issues.',
    icon: 'pi pi-stopwatch',
  },
  'created-vs-resolved': {
    kind: 'created-vs-resolved',
    title: 'Created versus resolved',
    description: 'Issues created and resolved per day, week or month.',
    icon: 'pi pi-arrows-h',
  },
  'resolution-time': {
    kind: 'resolution-time',
    title: 'Resolution time',
    description: 'Average, median and 90th percentile until resolved.',
    icon: 'pi pi-clock',
  },
  'time-tracking': {
    kind: 'time-tracking',
    title: 'Time tracking',
    description: 'Estimated time against spent.',
    icon: 'pi pi-hourglass',
  },
  workload: {
    kind: 'workload',
    title: 'Workload',
    description: 'Open issues and remaining estimate per person.',
    icon: 'pi pi-users',
  },
  version: {
    kind: 'version',
    title: 'Version',
    description: 'Progress and detail of the issues of a version.',
    icon: 'pi pi-tag',
  },
};

/** Groups of the hub, in display order. */
export const REPORT_GROUPS: readonly ReportGroup[] = [
  {
    id: 'agile',
    title: 'Agile',
    kinds: ['burndown', 'burnup', 'velocity', 'cumulative-flow', 'sprint-report'],
  },
  {
    id: 'flow',
    title: 'Time and flow',
    kinds: ['control', 'created-vs-resolved', 'resolution-time', 'time-tracking', 'workload'],
  },
  { id: 'versions', title: 'Versions', kinds: ['version'] },
];

export function isReportKind(value: string): value is ReportKind {
  return value in REPORT_META;
}
