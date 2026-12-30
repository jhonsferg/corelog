import { describe, expect, it } from 'vitest';

import { highlightSegments } from './groups';

describe('highlightSegments', () => {
  it('marks the words of the query, ignoring case and accents', () => {
    expect(highlightSegments('Export Navigation data', 'expor navigation')).toEqual([
      { text: 'Expor', match: true },
      { text: 't ', match: false },
      { text: 'Navigation', match: true },
      { text: ' data', match: false },
    ]);
  });

  it('returns the whole text unmarked when nothing matches or the query is empty', () => {
    expect(highlightSegments('Board', 'zzz')).toEqual([{ text: 'Board', match: false }]);
    expect(highlightSegments('Board', '  ')).toEqual([{ text: 'Board', match: false }]);
  });

  it('merges overlapping matches', () => {
    expect(highlightSegments('abcdef', 'abc cde')).toEqual([
      { text: 'abcde', match: true },
      { text: 'f', match: false },
    ]);
  });
});
