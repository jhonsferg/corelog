import { defineMessages } from '@corelog/core';

/** Texts of the card properties: labels, people in charge, due date and the label delete prompt. */
export const CARD_PROPERTIES_MESSAGES = defineMessages(
  {
    region: 'Propiedades de la tarjeta',
    labels: 'Etiquetas',
    deleteLabel: (name: string) => `Borrar la etiqueta ${name} del tablero`,
    newLabelName: 'Nombre de la etiqueta nueva',
    newLabelPlaceholder: 'Etiqueta nueva',
    labelColour: 'Color de la etiqueta',
    createLabel: 'Crear etiqueta',
    assignees: 'Responsables',
    removeAssignee: (name: string) => `Quitar a ${name}`,
    nobody: 'Nadie todavía.',
    addAssignee: 'Añadir responsable',
    noOneLeft: 'No queda nadie por añadir',
    unknownPerson: 'Otra persona',
    due: 'Fecha límite',
    done: 'Completada',
    deleteLabelTitle: 'Eliminar etiqueta',
    deleteLabelText: (name: string) =>
      `Se quitará «${name}» de todas las tarjetas del tablero y no se podrá recuperar.`,
    confirmDelete: 'Eliminar',
  },
  {
    region: 'Card properties',
    labels: 'Labels',
    deleteLabel: (name: string) => `Delete the label ${name} from the board`,
    newLabelName: 'Name of the new label',
    newLabelPlaceholder: 'New label',
    labelColour: 'Label colour',
    createLabel: 'Create label',
    assignees: 'Assignees',
    removeAssignee: (name: string) => `Remove ${name}`,
    nobody: 'Nobody yet.',
    addAssignee: 'Add assignee',
    noOneLeft: 'No one left to add',
    unknownPerson: 'Another person',
    due: 'Due date',
    done: 'Completed',
    deleteLabelTitle: 'Delete label',
    deleteLabelText: (name: string) =>
      `“${name}” will be removed from every card on the board and cannot be recovered.`,
    confirmDelete: 'Delete',
  },
);
