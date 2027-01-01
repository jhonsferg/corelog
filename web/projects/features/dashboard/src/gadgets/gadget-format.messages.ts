import { defineMessages } from '@corelog/core';

/** Texts of the gadget formatters. `locale` is the number and date locale of the language. */
export const GADGET_FORMAT_MESSAGES = defineMessages(
  {
    locale: 'es',
    months: ['ene', 'feb', 'mar', 'abr', 'may', 'jun', 'jul', 'ago', 'sep', 'oct', 'nov', 'dic'],
    verbs: {
      created: 'creó',
      movedTo: (value: string) => `movió a "${value}"`,
      changedStatus: 'cambió el estado de',
      assignedTo: (value: string) => `asignó a ${value}`,
      changedAssignee: 'cambió el responsable de',
      commented: 'comentó en',
      changedField: (field: string) => `cambió ${field} de`,
      updated: 'actualizó',
    },
    favoriteTypes: {
      project: 'Proyecto',
      filter: 'Filtro',
      board: 'Tablero',
      dashboard: 'Panel',
      issue: 'Incidencia',
    },
    columns: {
      key: 'Clave',
      summary: 'Resumen',
      status: 'Estado',
      priority: 'Prioridad',
      type: 'Tipo',
      assignee: 'Responsable',
      due: 'Vence',
      updated: 'Actualizada',
    },
    noValue: 'Sin valor',
  },
  {
    locale: 'en',
    months: ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'],
    verbs: {
      created: 'created',
      movedTo: (value: string) => `moved to "${value}"`,
      changedStatus: 'changed the status of',
      assignedTo: (value: string) => `assigned to ${value}`,
      changedAssignee: 'changed the assignee of',
      commented: 'commented on',
      changedField: (field: string) => `changed ${field} of`,
      updated: 'updated',
    },
    favoriteTypes: {
      project: 'Project',
      filter: 'Filter',
      board: 'Board',
      dashboard: 'Dashboard',
      issue: 'Issue',
    },
    columns: {
      key: 'Key',
      summary: 'Summary',
      status: 'Status',
      priority: 'Priority',
      type: 'Type',
      assignee: 'Assignee',
      due: 'Due',
      updated: 'Updated',
    },
    noValue: 'No value',
  },
);

/** The texts of the gadget formatters in the current language. */
export type GadgetFormatTexts = typeof GADGET_FORMAT_MESSAGES.es;
