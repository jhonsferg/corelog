import { type KanbanCard } from '@corelog/core';
import { describe, expect, it } from 'vitest';

import {
  countUndated,
  groupByDueDate,
  monthGrid,
  monthTitle,
  shiftMonth,
  yearMonthOf,
} from './calendar-month';

const card = (id: string, dueDate: string | null): KanbanCard => ({
  id,
  listId: 'l1',
  title: id,
  description: '',
  archived: false,
  version: 1,
  dueDate,
  done: false,
  labelIds: [],
  assigneeIds: [],
  tasks: 0,
  tasksDone: 0,
  commentCount: 0,
  files: 0,
});

describe('calendar month', () => {
  it('reads the month of a calendar day', () => {
    expect(yearMonthOf('2026-06-15')).toEqual({ year: 2026, month: 6 });
  });

  it('moves between months across the year boundary', () => {
    expect(shiftMonth({ year: 2026, month: 1 }, -1)).toEqual({ year: 2025, month: 12 });
    expect(shiftMonth({ year: 2026, month: 12 }, 1)).toEqual({ year: 2027, month: 1 });
    expect(shiftMonth({ year: 2026, month: 12 }, 13)).toEqual({ year: 2028, month: 1 });
    expect(shiftMonth({ year: 2026, month: 6 }, 0)).toEqual({ year: 2026, month: 6 });
  });

  it('titles a month in Spanish', () => {
    expect(monthTitle({ year: 2026, month: 6 })).toBe('Junio 2026');
    expect(monthTitle({ year: 2027, month: 1 })).toBe('Enero 2027');
  });

  it('shows six Monday-first weeks, starting on the Monday of the first week', () => {
    // 1 June 2026 is a Monday, so the grid starts on it and ends on 12 July.
    const grid = monthGrid({ year: 2026, month: 6 });
    expect(grid).toHaveLength(42);
    expect(grid[0]).toEqual({ date: '2026-06-01', day: 1, inMonth: true });
    expect(grid[41]).toEqual({ date: '2026-07-12', day: 12, inMonth: false });
    expect(grid.filter((day) => day.inMonth)).toHaveLength(30);
  });

  it('fills the first week with the end of the previous month', () => {
    // 1 March 2026 is a Sunday, so the grid starts on the Monday before it, 23 February.
    const grid = monthGrid({ year: 2026, month: 3 });
    expect(grid[0]).toEqual({ date: '2026-02-23', day: 23, inMonth: false });
    expect(grid[6]).toEqual({ date: '2026-03-01', day: 1, inMonth: true });
  });

  it('includes the leap day of a leap year inside its month', () => {
    const grid = monthGrid({ year: 2028, month: 2 });
    expect(grid.find((day) => day.date === '2028-02-29')).toEqual({
      date: '2028-02-29',
      day: 29,
      inMonth: true,
    });
  });

  it('groups the dated cards by their due day and leaves the undated out', () => {
    const cards = [
      card('a', '2026-06-20'),
      card('b', null),
      card('c', '2026-06-20'),
      card('d', '2026-06-21'),
    ];
    const groups = groupByDueDate(cards);
    expect(groups.get('2026-06-20')?.map((c) => c.id)).toEqual(['a', 'c']);
    expect(groups.get('2026-06-21')?.map((c) => c.id)).toEqual(['d']);
    expect(groups.size).toBe(2);
  });

  it('counts the cards without a due date', () => {
    expect(countUndated([card('a', null), card('b', '2026-06-20'), card('c', null)])).toBe(2);
    expect(countUndated([])).toBe(0);
  });
});
