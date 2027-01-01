import { type Language } from '@corelog/core';

import { BOARD_VIEW_MESSAGES } from './board-view.messages';

/** The views of a board: the lists with drag and drop, a table of the cards, or a month calendar. */
export type BoardView = 'board' | 'table' | 'calendar';

/** The views in the order the switcher shows them, with their labels in the given language. */
export function boardViewOptions(
  language: Language = 'es',
): readonly { readonly value: BoardView; readonly label: string }[] {
  const names = BOARD_VIEW_MESSAGES[language];
  return [
    { value: 'board', label: names.board },
    { value: 'table', label: names.table },
    { value: 'calendar', label: names.calendar },
  ];
}

/** The view named by the `view` query parameter; anything else is the board. */
export function parseBoardView(value: string | null): BoardView {
  return value === 'table' || value === 'calendar' ? value : 'board';
}

/** The `view` query parameter for a view. The board has none, so its URL stays as it was. */
export function viewQueryParam(view: BoardView): string | null {
  return view === 'board' ? null : view;
}
