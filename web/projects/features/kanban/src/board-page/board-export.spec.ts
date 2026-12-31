import {
  BOARD_EXPORT_COLUMNS,
  MAX_CELL_RUNES,
  MAX_ROWS,
  buildBoardExport,
  fitCell,
  formatDueDate,
} from './board-export';

const card = (title: string, dueDate: string | null = null, labelIds: string[] = []) => ({
  title,
  dueDate,
  labelIds,
});

const labels = [
  { id: 'red', name: 'Urgente' },
  { id: 'blue', name: 'Backend' },
];

describe('board export', () => {
  it('writes one row per card, in list order, with the board name as title', () => {
    const result = buildBoardExport({
      name: 'Roadmap',
      labels,
      lists: [
        { name: 'Por hacer', cards: [card('Login', '2026-03-09', ['red', 'blue'])] },
        { name: 'Hecho', cards: [card('Registro'), card('Perfil')] },
      ],
    });

    expect(result.table.title).toBe('Roadmap');
    expect(result.table.columns).toEqual(BOARD_EXPORT_COLUMNS);
    expect(result.table.rows).toEqual([
      ['Por hacer', 'Login', '09/03/2026', 'Urgente, Backend'],
      ['Hecho', 'Registro', '', ''],
      ['Hecho', 'Perfil', '', ''],
    ]);
    expect(result.omitted).toBe(0);
  });

  it('keeps the columns but no rows for an empty board', () => {
    const result = buildBoardExport({ name: 'Vacío', labels: [], lists: [] });
    expect(result.table.rows).toEqual([]);
    expect(result.table.columns.length).toBe(BOARD_EXPORT_COLUMNS.length);
  });

  it('leaves out label ids the board does not hold', () => {
    const result = buildBoardExport({
      name: 'B',
      labels,
      lists: [{ name: 'L', cards: [card('C', null, ['gone', 'red'])] }],
    });
    expect(result.table.rows[0][3]).toBe('Urgente');
  });

  it('cuts cells to the rune limit of the API, counting code points', () => {
    const long = 'ñ'.repeat(MAX_CELL_RUNES + 10);
    expect(Array.from(fitCell(long)).length).toBe(MAX_CELL_RUNES);
    expect(fitCell('corto')).toBe('corto');
    // An emoji is one code point but two UTF-16 units: it must not be split.
    const emoji = '🙂'.repeat(MAX_CELL_RUNES);
    expect(fitCell(emoji)).toBe(emoji);
  });

  it('keeps at most MAX_ROWS cards and reports how many were left out', () => {
    const cards = Array.from({ length: MAX_ROWS + 3 }, (_, i) => card(`C${i}`));
    const result = buildBoardExport({ name: 'Grande', labels: [], lists: [{ name: 'L', cards }] });
    expect(result.table.rows.length).toBe(MAX_ROWS);
    expect(result.omitted).toBe(3);
  });

  it('formats due dates as dd/MM/yyyy and leaves other text alone', () => {
    expect(formatDueDate('2026-12-31')).toBe('31/12/2026');
    expect(formatDueDate(null)).toBe('');
    expect(formatDueDate('pronto')).toBe('pronto');
  });
});
