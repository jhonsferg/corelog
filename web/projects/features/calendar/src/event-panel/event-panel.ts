import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import {
  injectMessages,
  parseRecurrence,
  summarizeRecurrence,
  type CalendarEventDetail,
  type CalendarItem,
  type RsvpResponse,
  RECURRENCE_MESSAGES,
} from '@corelog/core';
import { SidePanel } from '@corelog/ui/side-panel';
import { Button } from 'primeng/button';

import { injectCalendarLabels } from '../calendar-labels';
import { EVENT_PANEL_MESSAGES } from './event-panel.messages';

const RESPONSES: readonly RsvpResponse[] = ['accepted', 'tentative', 'declined'];

/** Details of one event occurrence: when, where, guests and their answers, with the actions the person may take. */
@Component({
  selector: 'app-event-panel',
  imports: [Button, SidePanel],
  templateUrl: './event-panel.html',
  styleUrl: './event-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class EventPanel {
  readonly open = input(false);
  /** The occurrence that was clicked. */
  readonly item = input<CalendarItem | null>(null);
  readonly detail = input<CalendarEventDetail | null>(null);
  readonly loading = input(false);
  readonly error = input<string | null>(null);
  readonly busy = input(false);

  readonly edit = output<void>();
  readonly remove = output<void>();
  readonly respond = output<RsvpResponse>();
  readonly closeRequested = output<void>();

  protected readonly t = injectMessages(EVENT_PANEL_MESSAGES);
  private readonly recurrenceTexts = injectMessages(RECURRENCE_MESSAGES);
  protected readonly labels = injectCalendarLabels();
  protected readonly responses = RESPONSES;

  protected readonly heading = computed(() => this.item()?.title ?? this.t().heading);
  protected readonly recurrence = computed(() => {
    const rule = this.detail()?.recurrenceRule;
    return rule ? summarizeRecurrence(parseRecurrence(rule), this.recurrenceTexts()) : null;
  });

  /** "viernes, 27 de noviembre · 10:00 - 11:00" or the day span for all-day items. */
  protected readonly when = computed(() => {
    const item = this.item();
    if (!item) return '';
    const { locale } = this.labels();
    const day = (iso: string, withYear: boolean): string =>
      new Date(iso).toLocaleDateString(locale, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        ...(withYear ? { year: 'numeric' as const } : {}),
      });
    if (item.allDay) {
      const start = new Date(`${item.date}T00:00:00`);
      const lastDay = new Date(item.endsAt);
      const last = new Date(
        lastDay.getUTCFullYear(),
        lastDay.getUTCMonth(),
        lastDay.getUTCDate() - 1,
      );
      const text = start.toLocaleDateString(locale, {
        weekday: 'long',
        day: 'numeric',
        month: 'long',
        year: 'numeric',
      });
      const allDay = this.t().allDay;
      const lastText = last.toLocaleDateString(locale, { day: 'numeric', month: 'long' });
      return last > start ? `${text} - ${lastText} (${allDay})` : `${text} (${allDay})`;
    }
    const time = (iso: string): string =>
      new Date(iso).toLocaleTimeString(locale, { hour: '2-digit', minute: '2-digit' });
    return `${day(item.startsAt, true)} · ${time(item.startsAt)} - ${time(item.endsAt)}`;
  });
}
