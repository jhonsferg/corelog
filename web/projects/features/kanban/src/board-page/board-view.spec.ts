import { describe, expect, it } from 'vitest';

import { BOARD_VIEW_OPTIONS, parseBoardView, viewQueryParam } from './board-view';

describe('board view', () => {
  it('reads the table and calendar views from the query parameter', () => {
    expect(parseBoardView('table')).toBe('table');
    expect(parseBoardView('calendar')).toBe('calendar');
  });

  it('shows the board for a missing or unknown view', () => {
    expect(parseBoardView(null)).toBe('board');
    expect(parseBoardView('')).toBe('board');
    expect(parseBoardView('Table')).toBe('board');
    expect(parseBoardView('gantt')).toBe('board');
  });

  it('leaves the board out of the URL and writes the other views', () => {
    expect(viewQueryParam('board')).toBeNull();
    expect(viewQueryParam('table')).toBe('table');
    expect(viewQueryParam('calendar')).toBe('calendar');
  });

  it('offers the three views in order with their Spanish labels', () => {
    expect(BOARD_VIEW_OPTIONS.map((option) => option.label)).toEqual([
      'Tablero',
      'Tabla',
      'Calendario',
    ]);
    expect(BOARD_VIEW_OPTIONS.map((option) => option.value)).toEqual([
      'board',
      'table',
      'calendar',
    ]);
  });
});
