import { defineMessages } from '@corelog/core';

export const ISSUE_LIST_MESSAGES = defineMessages(
  {
    columns: {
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
      updated: 'Actualizado',
    },
    unassigned: 'Sin asignar',
  },
  {
    columns: {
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
    unassigned: 'Unassigned',
  },
);

export type IssueListColumnTitles = typeof ISSUE_LIST_MESSAGES.es.columns;
