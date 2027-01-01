import { defineMessages } from '@corelog/core';

/** Texts of the planning helpers. `locale` is the number and date locale of the language. */
export const PLANNING_FORMAT_MESSAGES = defineMessages(
  {
    locale: 'es',
    sprintStatus: { planned: 'Planificado', active: 'Activo', closed: 'Cerrado' },
    noDates: 'Sin fechas',
    noEndDate: 'Sin fecha de fin',
    endsToday: 'Termina hoy',
    endedYesterday: 'Venció ayer',
    endedDaysAgo: (days: number) => `Venció hace ${days} días`,
    oneDayLeft: 'Queda 1 día',
    daysLeft: (days: number) => `Quedan ${days} días`,
    point: { one: 'pt', many: 'pts' },
    issue: { one: 'incidencia', many: 'incidencias' },
    hour: 'h',
  },
  {
    locale: 'en',
    sprintStatus: { planned: 'Planned', active: 'Active', closed: 'Closed' },
    noDates: 'No dates',
    noEndDate: 'No end date',
    endsToday: 'Ends today',
    endedYesterday: 'Ended yesterday',
    endedDaysAgo: (days: number) => `Ended ${days} days ago`,
    oneDayLeft: '1 day left',
    daysLeft: (days: number) => `${days} days left`,
    point: { one: 'pt', many: 'pts' },
    issue: { one: 'issue', many: 'issues' },
    hour: 'h',
  },
);

/** The texts of the planning helpers in the current language. */
export type PlanningFormatTexts = typeof PLANNING_FORMAT_MESSAGES.es;
