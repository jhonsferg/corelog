import { CatalogItem, CatalogKind } from '@corelog/core';

/** Spanish wording of one catalog. */
export interface CatalogCopy {
  readonly kind: CatalogKind;
  /** Tab label and table title. */
  readonly title: string;
  readonly intro: string;
  /** Singular noun with article for sentences ("the issue type"). */
  readonly one: string;
  /** Singular noun without article, used in titles ("New issue type"). */
  readonly oneBare: string;
  readonly createLabel: string;
  readonly newTitle: string;
  readonly editTitle: string;
  readonly emptyTitle: string;
  /** The catalog items carry an icon and a color. */
  readonly hasIcon: boolean;
  readonly nameMax: number;
}

export const CATALOG_COPY: Readonly<Record<CatalogKind, CatalogCopy>> = {
  'issue-types': {
    kind: 'issue-types',
    title: 'Issue types',
    intro:
      'Types classify the work: tasks, bugs, stories. The epic and the subtask are required and cannot be deleted.',
    one: 'the issue type',
    oneBare: 'issue type',
    createLabel: 'New type',
    newTitle: 'New issue type',
    editTitle: 'Edit issue type',
    emptyTitle: 'No issue types yet',
    hasIcon: true,
    nameMax: 60,
  },
  priorities: {
    kind: 'priorities',
    title: 'Priorities',
    intro:
      'Priorities indicate urgency. Drag the rows to order them from the most to the least urgent.',
    one: 'the priority',
    oneBare: 'priority',
    createLabel: 'New priority',
    newTitle: 'New priority',
    editTitle: 'Edit priority',
    emptyTitle: 'No priorities yet',
    hasIcon: true,
    nameMax: 40,
  },
  resolutions: {
    kind: 'resolutions',
    title: 'Resolutions',
    intro:
      'The resolution explains how an issue ended: done, discarded, duplicate. It is set when resolving it.',
    one: 'the resolution',
    oneBare: 'resolution',
    createLabel: 'New resolution',
    newTitle: 'New resolution',
    editTitle: 'Edit resolution',
    emptyTitle: 'No resolutions yet',
    hasIcon: false,
    nameMax: 60,
  },
};

export const CATALOG_TABS: readonly CatalogCopy[] = [
  CATALOG_COPY['issue-types'],
  CATALOG_COPY.priorities,
  CATALOG_COPY.resolutions,
];

/** "3 issues", "1 issue", "No issues". */
export function usageText(count: number): string {
  if (count === 0) return 'No issues';
  return count === 1 ? '1 issue' : `${count} issues`;
}

/** Hierarchy label shown next to protected types, or null for standard types. */
export function hierarchyText(item: Pick<CatalogItem, 'hierarchyLevel'>): string | null {
  if (item.hierarchyLevel === 1) return 'Epic level';
  if (item.hierarchyLevel === -1) return 'Subtask level';
  return null;
}

/** Why an item cannot be deleted, or null when it can be tried. */
export function protectedReason(
  kind: CatalogKind,
  item: CatalogItem,
  total: number,
): string | null {
  if (kind === 'issue-types' && item.hierarchyLevel === 1) {
    return 'The epic is required and cannot be deleted.';
  }
  if (kind === 'issue-types' && item.hierarchyLevel === -1) {
    return 'The subtask is required and cannot be deleted.';
  }
  if (total <= 1) return 'It is the only item of the catalog.';
  return null;
}
