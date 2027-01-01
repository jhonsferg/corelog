import { defineMessages } from '@corelog/core';

/** Texts of the board grid. `locale` is the number locale of the language. */
export const BOARD_GRID_MESSAGES = defineMessages(
  {
    locale: 'es',
    unassigned: 'Sin asignar',
    otherLane: 'Otras',
    moved: (cardKey: string, columnName: string) => `${cardKey} movida a ${columnName}`,
    hours: 'h',
    points: 'pts',
  },
  {
    locale: 'en',
    unassigned: 'Unassigned',
    otherLane: 'Others',
    moved: (cardKey: string, columnName: string) => `${cardKey} moved to ${columnName}`,
    hours: 'h',
    points: 'pts',
  },
);

/** The texts of the board grid in the current language. */
export type BoardGridTexts = typeof BOARD_GRID_MESSAGES.es;
