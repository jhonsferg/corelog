import { defineMessages } from '@corelog/core';

export const ISSUE_BULK_DIALOG_MESSAGES = defineMessages(
  {
    headings: {
      assign: 'Asignar incidencias',
      set_priority: 'Cambiar la prioridad',
      move: 'Mover a otro proyecto',
      delete: 'Eliminar incidencias',
    },
    submitLabels: {
      assign: 'Asignar',
      set_priority: 'Cambiar prioridad',
      move: 'Mover',
      delete: 'Eliminar',
    },
    forbidden: 'No tienes permiso para cambiar esta incidencia.',
    notFound: 'La incidencia ya no existe.',
    labelNotInProject: 'Una etiqueta no existe en el proyecto de esta incidencia.',
    moveMappingRequired: 'El proyecto de destino no admite su tipo, prioridad o estado.',
    fallbackFailure: 'No se pudo cambiar.',
    countText: (count: number) =>
      count === 1 ? '1 incidencia seleccionada' : `${count} incidencias seleccionadas`,
    assignee: 'Responsable',
    assigneeHelper: 'Déjalo vacío para quitar el responsable.',
    unassigned: 'Sin asignar',
    priority: 'Prioridad',
    targetProject: 'Proyecto de destino',
    moveNote:
      'Si el destino no admite el tipo, la prioridad o el estado de una incidencia, se indicará abajo y esa incidencia no se moverá.',
    deleteNote: 'Las incidencias dejarán de aparecer en listas, tableros y búsquedas.',
    close: 'Cerrar',
    cancel: 'Cancelar',
    pickPriority: 'Elige una prioridad.',
    pickProject: 'Elige el proyecto de destino.',
    changedOne: 'Se cambió 1 incidencia',
    changedMany: (count: number) => `Se cambiaron ${count} incidencias`,
    partialResult: (succeeded: number, failed: number) =>
      `Se cambiaron ${succeeded} y no se pudieron cambiar ${failed}.`,
    noneChanged: 'No se pudo cambiar ninguna incidencia.',
  },
  {
    headings: {
      assign: 'Assign issues',
      set_priority: 'Change the priority',
      move: 'Move to another project',
      delete: 'Delete issues',
    },
    submitLabels: {
      assign: 'Assign',
      set_priority: 'Change priority',
      move: 'Move',
      delete: 'Delete',
    },
    forbidden: 'You do not have permission to change this issue.',
    notFound: 'The issue no longer exists.',
    labelNotInProject: 'A label does not exist in the project of this issue.',
    moveMappingRequired: 'The target project does not support its type, priority or status.',
    fallbackFailure: 'It could not be changed.',
    countText: (count: number) => (count === 1 ? '1 issue selected' : `${count} issues selected`),
    assignee: 'Assignee',
    assigneeHelper: 'Leave it empty to remove the assignee.',
    unassigned: 'Unassigned',
    priority: 'Priority',
    targetProject: 'Target project',
    moveNote:
      'If the target does not support the type, priority or status of an issue, it is listed below and that issue is not moved.',
    deleteNote: 'Issues will stop appearing in lists, boards and searches.',
    close: 'Close',
    cancel: 'Cancel',
    pickPriority: 'Choose a priority.',
    pickProject: 'Choose the target project.',
    changedOne: 'Changed 1 issue',
    changedMany: (count: number) => `Changed ${count} issues`,
    partialResult: (succeeded: number, failed: number) =>
      `Changed ${succeeded} and could not change ${failed}.`,
    noneChanged: 'No issue could be changed.',
  },
);

export type BulkDialogTexts = typeof ISSUE_BULK_DIALOG_MESSAGES.es;
