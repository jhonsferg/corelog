import { defineMessages } from '@corelog/core';

/** Field names shown as column titles and as sort labels in the navigator. */
export const NAVIGATOR_FIELD_MESSAGES = defineMessages(
  {
    key: 'Clave',
    summary: 'Resumen',
    type: 'Tipo',
    status: 'Estado',
    priority: 'Prioridad',
    assignee: 'Responsable',
    reporter: 'Informante',
    project: 'Proyecto',
    labels: 'Etiquetas',
    points: 'Puntos',
    due: 'Vencimiento',
    created: 'Creada',
    updated: 'Actualizada',
  },
  {
    key: 'Key',
    summary: 'Summary',
    type: 'Type',
    status: 'Status',
    priority: 'Priority',
    assignee: 'Assignee',
    reporter: 'Reporter',
    project: 'Project',
    labels: 'Labels',
    points: 'Points',
    due: 'Due date',
    created: 'Created',
    updated: 'Updated',
  },
);

export type NavigatorFieldTitles = typeof NAVIGATOR_FIELD_MESSAGES.es;
