import type { RoadmapBar, RoadmapGroupBy } from '@corelog/core';
import type { TimelineBand, TimelineRow } from '@corelog/ui/timeline';

import { ROADMAP_FORMAT_MESSAGES, type RoadmapFormatTexts } from './roadmap-format.messages';

const DEFAULT_TEXTS = ROADMAP_FORMAT_MESSAGES.es;
const ISO_DAY = /^(\d{4})-(\d{2})-(\d{2})/;

/** Short date ("3 dic 2026") of an ISO day, in the given texts; a missing date gets its own label. */
export function formatDay(
  iso: string | null,
  texts: RoadmapFormatTexts = DEFAULT_TEXTS,
): string {
  const match = iso ? ISO_DAY.exec(iso) : null;
  if (!match) return texts.noDate;
  return `${Number(match[3])} ${texts.months[Number(match[2]) - 1]} ${match[1]}`;
}

/** "3 dic 2026 - 20 dic 2026", or a single date when both ends are the same. */
export function formatRange(
  start: string | null,
  end: string | null,
  texts: RoadmapFormatTexts = DEFAULT_TEXTS,
): string {
  if (!start && !end) return texts.noDates;
  if (!start || !end || start === end) return formatDay(start ?? end, texts);
  return `${formatDay(start, texts)} - ${formatDay(end, texts)}`;
}

/** Status text of a bar for its kind. */
export function statusLabel(bar: RoadmapBar, texts: RoadmapFormatTexts = DEFAULT_TEXTS): string {
  if (bar.kind === 'sprint') {
    return (texts.sprintStatuses as Readonly<Record<string, string>>)[bar.status] ?? bar.status;
  }
  if (bar.kind === 'version') {
    return (texts.versionStatuses as Readonly<Record<string, string>>)[bar.status] ?? bar.status;
  }
  return (texts.categories as Readonly<Record<string, string>>)[bar.statusCategory] ?? bar.status;
}

/** Sentence read by assistive technology and shown in tooltips. */
export function describeBar(bar: RoadmapBar, texts: RoadmapFormatTexts = DEFAULT_TEXTS): string {
  const parts = [statusLabel(bar, texts), formatRange(bar.start, bar.end, texts)];
  if (bar.progress.total > 0) {
    parts.push(texts.percentDone(bar.progress.percent, bar.progress.done, bar.progress.total));
  }
  return parts.join(', ');
}

export function toTimelineRow(
  bar: RoadmapBar,
  texts: RoadmapFormatTexts = DEFAULT_TEXTS,
): TimelineRow {
  return {
    id: bar.id,
    title: bar.title,
    key: bar.key || undefined,
    category: bar.statusCategory,
    percent: bar.progress.percent,
    start: bar.start,
    end: bar.end,
    description: describeBar(bar, texts),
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

/** Spanish names of the groupings, until the page reads them from its texts. */
export const GROUP_LABELS: Readonly<Record<RoadmapGroupBy, string>> = DEFAULT_TEXTS.groups;
