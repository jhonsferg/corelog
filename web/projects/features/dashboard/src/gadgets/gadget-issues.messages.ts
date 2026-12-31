import { defineMessages } from '@corelog/core';

export const GADGET_ISSUES_MESSAGES = defineMessages(
  {
    issues: 'Incidencias',
    emptyCreated: 'Todavía no has creado incidencias.',
    emptyFilter: 'El filtro no devuelve incidencias.',
    emptyOpen: 'No tienes incidencias abiertas.',
    unassigned: 'Sin asignar',
    showing: (shown: number, total: number) => `Mostrando ${shown} de ${total} incidencias.`,
  },
  {
    issues: 'Issues',
    emptyCreated: 'You have not created any issues yet.',
    emptyFilter: 'The filter returns no issues.',
    emptyOpen: 'You have no open issues.',
    unassigned: 'Unassigned',
    showing: (shown: number, total: number) => `Showing ${shown} of ${total} issues.`,
  },
);
