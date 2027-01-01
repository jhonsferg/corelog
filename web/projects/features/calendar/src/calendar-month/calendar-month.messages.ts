import { defineMessages } from '@corelog/core';

export const CALENDAR_MONTH_MESSAGES = defineMessages(
  {
    gridLabel: 'Calendario del mes',
    weekdays: ['Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb', 'Dom'],
    today: 'hoy',
    openDay: (day: string) => `Ver el día ${day}`,
    dayCount: (count: number) => `${count} ${count === 1 ? 'elemento' : 'elementos'}`,
    allItems: (count: number) => `Ver los ${count} elementos del día`,
    more: (count: number) => `+${count} más`,
  },
  {
    gridLabel: 'Month calendar',
    weekdays: ['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'],
    today: 'today',
    openDay: (day: string) => `Open ${day}`,
    dayCount: (count: number) => `${count} ${count === 1 ? 'item' : 'items'}`,
    allItems: (count: number) => `Show the ${count} items of the day`,
    more: (count: number) => `+${count} more`,
  },
);
