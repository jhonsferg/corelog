import type { RoadmapBar, RoadmapGroupBy } from '@corelog/core';
import type { TimelineBand, TimelineRow } from '@corelog/ui/timeline';

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];
const ISO_DAY = /^(\d{4})-(\d{2})-(\d{2})/;

/** Short date ("Dec 3, 2026") of an ISO day; an em-free dash for a missing date. */
export function formatDay(iso: string | null): string {
  const match = iso ? ISO_DAY.exec(iso) : null;
  if (!match) return 'No date';
  return `${MONTHS[Number(match[2]) - 1]} ${Number(match[3])}, ${match[1]}`;
}

/** "Dec 3, 2026 - Dec 20, 2026", or a single date when both ends are the same. */
export function formatRange(start: string | null, end: string | null): string {
  if (!start && !end) return 'No dates';
  if (!start || !end || start === end) return formatDay(start ?? end);
  return `${formatDay(start)} - ${formatDay(end)}`;
}

export const CATEGORY_LABELS: Readonly<Record<string, string>> = {
  todo: 'To Do',
  in_progress: 'In Progress',
  done: 'Done',
};

const SPRINT_STATUS: Readonly<Record<string, string>> = {
  planned: 'Planned',
  future: 'Planned',
  active: 'Active',
  closed: 'Closed',
  completed: 'Closed',
};

const VERSION_STATUS: Readonly<Record<string, string>> = {
  unreleased: 'Unreleased',
  released: 'Released',
  archived: 'Archived',
};

/** Status text of a bar for its kind. */
export function statusLabel(bar: RoadmapBar): string {
  if (bar.kind === 'sprint') return SPRINT_STATUS[bar.status] ?? bar.status;
  if (bar.kind === 'version') return VERSION_STATUS[bar.status] ?? bar.status;
  return CATEGORY_LABELS[bar.statusCategory] ?? bar.status;
}

/** Sentence read by assistive technology and shown in tooltips. */
export function describeBar(bar: RoadmapBar): string {
  const parts = [statusLabel(bar), formatRange(bar.start, bar.end)];
  if (bar.progress.total > 0) {
    parts.push(
      `${bar.progress.percent} % completed (${bar.progress.done} of ${bar.progress.total})`,
    );
  }
  return parts.join(', ');
}

export function toTimelineRow(bar: RoadmapBar): TimelineRow {
  return {
    id: bar.id,
    title: bar.title,
    key: bar.key || undefined,
    category: bar.statusCategory,
    percent: bar.progress.percent,
    start: bar.start,
    end: bar.end,
    description: describeBar(bar),
  };
}

export function toBand(bar: RoadmapBar): TimelineBand {
  return {
    id: bar.id,
    label: bar.title,
    kind: bar.kind === 'sprint' ? 'sprint' : 'version',
    start: bar.start,
    end: bar.end,
  };
}

export const GROUP_LABELS: Readonly<Record<RoadmapGroupBy, string>> = {
  epic: 'Epics',
  version: 'Versions',
  sprint: 'Sprints',
};
