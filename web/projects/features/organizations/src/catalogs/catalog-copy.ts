import { CatalogItem, CatalogKind } from '@corelog/core';

import { CatalogHelperTexts, CatalogTexts } from './catalog-copy.messages';

/** Catalog kinds in tab order. */
export const CATALOG_ORDER: readonly CatalogKind[] = ['issue-types', 'priorities', 'resolutions'];

/** Structure of each catalog; the wording comes from the messages in the interface language. */
interface CatalogStructure {
  readonly kind: CatalogKind;
  /** The catalog items carry an icon and a color. */
  readonly hasIcon: boolean;
  readonly nameMax: number;
}

const CATALOG_STRUCTURE: Readonly<Record<CatalogKind, CatalogStructure>> = {
  'issue-types': { kind: 'issue-types', hasIcon: true, nameMax: 60 },
  priorities: { kind: 'priorities', hasIcon: true, nameMax: 40 },
  resolutions: { kind: 'resolutions', hasIcon: false, nameMax: 60 },
};

/** Wording and structure of one catalog in the interface language. */
export interface CatalogCopy extends CatalogStructure {
  /** Tab label and table title. */
  readonly title: string;
  readonly intro: string;
  /** Singular noun with article for sentences ("el tipo de incidencia"). */
  readonly one: string;
  /** Singular noun without article, used in titles ("Nuevo tipo de incidencia"). */
  readonly oneBare: string;
  readonly createLabel: string;
  readonly newTitle: string;
  readonly editTitle: string;
  readonly emptyTitle: string;
}

/** The copy of one catalog, from the texts in the current language. */
export function catalogCopy(kind: CatalogKind, texts: CatalogTexts): CatalogCopy {
  return { ...CATALOG_STRUCTURE[kind], ...texts[kind] };
}

/** "3 incidencias", "1 incidencia", "Sin incidencias". */
export function usageText(count: number, texts: CatalogHelperTexts): string {
  if (count === 0) return texts.noUsage;
  return count === 1 ? texts.oneUsage : texts.manyUsage(count);
}

/** Hierarchy label shown next to protected types, or null for standard types. */
export function hierarchyText(
  item: Pick<CatalogItem, 'hierarchyLevel'>,
  texts: CatalogHelperTexts,
): string | null {
  if (item.hierarchyLevel === 1) return texts.epicLevel;
  if (item.hierarchyLevel === -1) return texts.subtaskLevel;
  return null;
}

/** Why an item cannot be deleted, or null when it can be tried. */
export function protectedReason(
  kind: CatalogKind,
  item: CatalogItem,
  total: number,
  texts: CatalogHelperTexts,
): string | null {
  if (kind === 'issue-types' && item.hierarchyLevel === 1) return texts.epicRequired;
  if (kind === 'issue-types' && item.hierarchyLevel === -1) return texts.subtaskRequired;
  if (total <= 1) return texts.onlyItem;
  return null;
}
