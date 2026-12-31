import { ChangeDetectionStrategy, Component, computed, input, output, signal } from '@angular/core';
import { type KanbanCard } from '@corelog/core';
import { toIsoDate } from '@corelog/ui/date-field';
import { Button } from 'primeng/button';

import {
  WEEKDAYS,
  type CalendarDay,
  type YearMonth,
  countUndated,
  groupByDueDate,
  monthGrid,
  monthTitle,
  shiftMonth,
  yearMonthOf,
} from './calendar-month';

interface GridDay extends CalendarDay {
  readonly today: boolean;
  readonly cards: readonly KanbanCard[];
}

/**
 * The cards of the board on a month grid, by due date. It shows the month of the day it was opened
 * on, moves month by month, and only opens cards: their dates are changed in the card panel.
 */
@Component({
  selector: 'app-board-calendar',
  imports: [Button],
  templateUrl: './board-calendar.html',
  styleUrl: './board-calendar.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardCalendar {
  /** The cards as the board shows them: archived ones and filtered-out cards already left out. */
  readonly cards = input.required<readonly KanbanCard[]>();
  readonly opened = output<string>();

  protected readonly weekdays = WEEKDAYS;
  private readonly today = toIsoDate(new Date());
  protected readonly anchor = signal<YearMonth>(yearMonthOf(this.today));
  protected readonly title = computed(() => monthTitle(this.anchor()));
  protected readonly undated = computed(() => countUndated(this.cards()));
  protected readonly days = computed<readonly GridDay[]>(() => {
    const byDay = groupByDueDate(this.cards());
    return monthGrid(this.anchor()).map((day) => ({
      ...day,
      today: day.date === this.today,
      cards: byDay.get(day.date) ?? [],
    }));
  });

  protected shift(steps: number): void {
    this.anchor.set(shiftMonth(this.anchor(), steps));
  }

  protected goToday(): void {
    this.anchor.set(yearMonthOf(this.today));
  }

  protected overdue(card: KanbanCard): boolean {
    return !card.done && card.dueDate !== null && card.dueDate < this.today;
  }
}
