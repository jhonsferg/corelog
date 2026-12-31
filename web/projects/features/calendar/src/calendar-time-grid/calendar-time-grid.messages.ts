import { defineMessages } from '@corelog/core';

export const CALENDAR_TIME_GRID_MESSAGES = defineMessages(
  {
    openDay: (day: string) => `Ver el día ${day}`,
    allDay: 'Todo el día',
  },
  {
    openDay: (day: string) => `Open ${day}`,
    allDay: 'All day',
  },
);
