import { defineMessages } from '@corelog/core';

/** Labels of the calendar item kinds, groups, colors, answers and visibility levels. */
export const CALENDAR_LABEL_MESSAGES = defineMessages(
  {
    kinds: {
      event: 'Evento',
      issue_due: 'Vence una incidencia',
      issue_start: 'Empieza una incidencia',
      sprint_start: 'Inicio de sprint',
      sprint_end: 'Fin de sprint',
      version_release: 'Lanzamiento de versión',
    },
    groups: {
      events: 'Eventos',
      issues: 'Incidencias',
      sprints: 'Sprints',
      versions: 'Versiones',
    },
    colors: {
      blue: 'Azul',
      indigo: 'Índigo',
      purple: 'Morado',
      pink: 'Rosa',
      red: 'Rojo',
      orange: 'Naranja',
      amber: 'Ámbar',
      green: 'Verde',
      teal: 'Turquesa',
      gray: 'Gris',
    },
    rsvp: {
      needs_action: 'Sin responder',
      accepted: 'Asistiré',
      declined: 'No asistiré',
      tentative: 'Quizá',
    },
    visibility: {
      private: 'Solo yo y los invitados',
      project: 'Miembros del proyecto',
      organization: 'Toda la organización',
    },
    allDay: 'Todo el día',
    itemAria: (kind: string, title: string, time: string, project: string | null) =>
      `${kind}: ${title}, ${time}${project ? `, proyecto ${project}` : ''}`,
  },
  {
    kinds: {
      event: 'Event',
      issue_due: 'Issue due',
      issue_start: 'Issue starts',
      sprint_start: 'Sprint start',
      sprint_end: 'Sprint end',
      version_release: 'Version release',
    },
    groups: {
      events: 'Events',
      issues: 'Issues',
      sprints: 'Sprints',
      versions: 'Versions',
    },
    colors: {
      blue: 'Blue',
      indigo: 'Indigo',
      purple: 'Purple',
      pink: 'Pink',
      red: 'Red',
      orange: 'Orange',
      amber: 'Amber',
      green: 'Green',
      teal: 'Teal',
      gray: 'Gray',
    },
    rsvp: {
      needs_action: 'No response',
      accepted: 'Attending',
      declined: 'Not attending',
      tentative: 'Maybe',
    },
    visibility: {
      private: 'Only me and guests',
      project: 'Project members',
      organization: 'Whole organization',
    },
    allDay: 'All day',
    itemAria: (kind: string, title: string, time: string, project: string | null) =>
      `${kind}: ${title}, ${time}${project ? `, project ${project}` : ''}`,
  },
);
