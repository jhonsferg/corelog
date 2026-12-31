/** The views of a board: the lists with drag and drop, a table of the cards, or a month calendar. */
export type BoardView = 'board' | 'table' | 'calendar';

/** The views in the order the switcher shows them, with their labels. */
export const BOARD_VIEW_OPTIONS: readonly { readonly value: BoardView; readonly label: string }[] =
  [
    { value: 'board', label: 'Tablero' },
    { value: 'table', label: 'Tabla' },
    { value: 'calendar', label: 'Calendario' },
  ];

/** The view named by the `view` query parameter; anything else is the board. */
export function parseBoardView(value: string | null): BoardView {
  return value === 'table' || value === 'calendar' ? value : 'board';
}

/** The `view` query parameter for a view. The board has none, so its URL stays as it was. */
export function viewQueryParam(view: BoardView): string | null {
  return view === 'board' ? null : view;
}
