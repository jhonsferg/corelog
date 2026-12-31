import { defineMessages } from '@corelog/core';

export const ROADMAP_FORMAT_MESSAGES = defineMessages(
  {
    locale: 'es',
    months: ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'],
    noDate: 'Sin fecha',
    noDates: 'Sin fechas',
    percentDone: (percent: number, done: number, total: number) =>
      `${percent} % completado (${done} de ${total})`,
    categories: {
      todo: 'Por hacer',
      in_progress: 'En curso',
      done: 'Terminada',
    },
    sprintStatuses: {
      planned: 'Planificado',
      future: 'Planificado',
      active: 'Activo',
      closed: 'Cerrado',
      completed: 'Cerrado',
    },
    versionStatuses: {
      unreleased: 'Sin publicar',
      released: 'Publicada',
      archived: 'Archivada',
    },
    groups: {
      epic: 'Épicas',
      version: 'Versiones',
      sprint: 'Sprints',
    },
  },
  {
    locale: 'en',
    months: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
    noDate: 'No date',
    noDates: 'No dates',
    percentDone: (percent: number, done: number, total: number) =>
      `${percent} % done (${done} of ${total})`,
    categories: {
      todo: 'To do',
      in_progress: 'In progress',
      done: 'Done',
    },
    sprintStatuses: {
      planned: 'Planned',
      future: 'Planned',
      active: 'Active',
      closed: 'Closed',
      completed: 'Closed',
    },
    versionStatuses: {
      unreleased: 'Unreleased',
      released: 'Released',
      archived: 'Archived',
    },
    groups: {
      epic: 'Epics',
      version: 'Versions',
      sprint: 'Sprints',
    },
  },
);

/** The texts of the roadmap formatters in the current language. */
export type RoadmapFormatTexts = typeof ROADMAP_FORMAT_MESSAGES.es;
