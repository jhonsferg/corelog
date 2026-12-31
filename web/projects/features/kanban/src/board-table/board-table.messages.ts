import { defineMessages } from '@corelog/core';

/** Texts of the board table view. */
export const BOARD_TABLE_MESSAGES = defineMessages(
  {
    caption: 'Tarjetas del tablero',
    columns: {
      title: 'Tarjeta',
      list: 'Lista',
      people: 'Responsables',
      labels: 'Etiquetas',
      due: 'Vence',
      progress: 'Tareas',
    },
    noDue: 'Sin fecha',
    noTasks: 'Sin tareas',
    empty: 'No hay tarjetas que mostrar.',
  },
  {
    caption: 'Cards on the board',
    columns: {
      title: 'Card',
      list: 'List',
      people: 'Assignees',
      labels: 'Labels',
      due: 'Due',
      progress: 'Tasks',
    },
    noDue: 'No date',
    noTasks: 'No tasks',
    empty: 'There are no cards to show.',
  },
);
