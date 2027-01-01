import { computed, type Signal } from '@angular/core';
import { injectMessages, type ReportKind } from '@corelog/core';

import { REPORT_CATALOG_MESSAGES } from './report-catalog.messages';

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

/** The reports of the catalog and their groups, in one language. */
export interface ReportCatalog {
  readonly meta: Readonly<Record<ReportKind, ReportMeta>>;
  /** Groups of the hub, in display order. */
  readonly groups: readonly ReportGroup[];
}

export type ReportCatalogTexts = (typeof REPORT_CATALOG_MESSAGES)['es'];

const REPORT_ICONS: Readonly<Record<ReportKind, string>> = {
  burndown: 'pi pi-chart-line',
  burnup: 'pi pi-arrow-up-right',
  velocity: 'pi pi-gauge',
  'cumulative-flow': 'pi pi-chart-bar',
  'sprint-report': 'pi pi-flag',
  control: 'pi pi-stopwatch',
  'created-vs-resolved': 'pi pi-arrows-h',
  'resolution-time': 'pi pi-clock',
  'time-tracking': 'pi pi-hourglass',
  workload: 'pi pi-users',
  version: 'pi pi-tag',
};

const GROUP_KINDS: readonly {
  readonly id: Exclude<ReportGroupId, 'other'>;
  readonly kinds: readonly ReportKind[];
}[] = [
  {
    id: 'agile',
    kinds: ['burndown', 'burnup', 'velocity', 'cumulative-flow', 'sprint-report'],
  },
  {
    id: 'flow',
    kinds: ['control', 'created-vs-resolved', 'resolution-time', 'time-tracking', 'workload'],
  },
  { id: 'versions', kinds: ['version'] },
];

/** The catalog built from the texts of one language. */
export function reportCatalog(texts: ReportCatalogTexts): ReportCatalog {
  const meta = Object.fromEntries(
    (Object.keys(REPORT_ICONS) as ReportKind[]).map((kind) => [
      kind,
      {
        kind,
        title: texts.kinds[kind].title,
        description: texts.kinds[kind].description,
        icon: REPORT_ICONS[kind],
      },
    ]),
  ) as Record<ReportKind, ReportMeta>;
  const groups = GROUP_KINDS.map((group) => ({
    id: group.id,
    title: texts.groups[group.id],
    kinds: group.kinds,
  }));
  return { meta, groups };
}

/** The catalog in the current language; call it in an injection context. */
export function injectReportCatalog(): Signal<ReportCatalog> {
  const texts = injectMessages(REPORT_CATALOG_MESSAGES);
  return computed(() => reportCatalog(texts()));
}

export function isReportKind(value: string): value is ReportKind {
  return value in REPORT_ICONS;
}
