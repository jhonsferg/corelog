import { defineMessages } from '@corelog/core';

/** Texts of the chart gadgets: series, tables and empty states. */
export const GADGET_CHART_MESSAGES = defineMessages(
  {
    other: 'Otros',
    issues: 'Incidencias',
    group: 'Grupo',
    noIssues: 'Sin incidencias para mostrar.',
    noIssuesDescription: 'Cuando haya incidencias que coincidan, verás aquí el reparto.',
    day: 'Día',
    created: 'Creadas',
    resolved: 'Resueltas',
    noActivity: 'Sin actividad en este periodo.',
    noActivityDescription: 'No se crearon ni resolvieron incidencias en los días elegidos.',
    pending: 'Pendiente',
    ideal: 'Ideal',
    noSprint: 'No hay un sprint activo.',
    noSprintDescription: 'Cuando un sprint de tus proyectos esté activo, verás su burndown aquí.',
  },
  {
    other: 'Other',
    issues: 'Issues',
    group: 'Group',
    noIssues: 'No issues to show.',
    noIssuesDescription: 'When matching issues exist, the split will show here.',
    day: 'Day',
    created: 'Created',
    resolved: 'Resolved',
    noActivity: 'No activity in this period.',
    noActivityDescription: 'No issues were created or resolved on the chosen days.',
    pending: 'Pending',
    ideal: 'Ideal',
    noSprint: 'There is no active sprint.',
    noSprintDescription:
      'When a sprint in your projects is active, you will see its burndown here.',
  },
);

/** The texts of the chart gadgets in the current language. */
export type GadgetChartTexts = typeof GADGET_CHART_MESSAGES.es;
