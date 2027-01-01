import { defineMessages } from '@corelog/core';

export const TIMESHEET_PAGE_MESSAGES = defineMessages(
  {
    title: 'Mi hoja de horas',
    subtitle: 'El tiempo que registraste cada día de la semana.',
    previousWeek: 'Semana anterior',
    thisWeek: 'Esta semana',
    nextWeek: 'Semana siguiente',
    emptyTitle: 'Sin tiempo registrado esta semana',
    emptyDescription: 'Registra tiempo desde una incidencia con la acción «Registrar tiempo».',
    caption: 'Tiempo registrado por incidencia y día',
    issueHead: 'Incidencia',
    total: 'Total',
    dayTotal: 'Total del día',
    capacityOf: (day: string) => `Capacidad del ${day}`,
  },
  {
    title: 'My timesheet',
    subtitle: 'The time you logged each day of the week.',
    previousWeek: 'Previous week',
    thisWeek: 'This week',
    nextWeek: 'Next week',
    emptyTitle: 'No time logged this week',
    emptyDescription: 'Log time from an issue with the “Log time” action.',
    caption: 'Time logged per issue and day',
    issueHead: 'Issue',
    total: 'Total',
    dayTotal: 'Day total',
    capacityOf: (day: string) => `Capacity of ${day}`,
  },
);
