import { defineMessages } from '@corelog/core';

/** Texts of the card checklists. */
export const CARD_CHECKLISTS_MESSAGES = defineMessages(
  {
    heading: 'Listas de tareas',
    removeList: (title: string) => `Eliminar la lista ${title}`,
    removeTask: (text: string) => `Eliminar la tarea ${text}`,
    newTaskPlaceholder: 'Nueva tarea y Enter',
    newTaskIn: (title: string) => `Nueva tarea en ${title}`,
    newListPlaceholder: 'Nueva lista de tareas y Enter',
    newListLabel: 'Título de la lista de tareas nueva',
    deleteHeading: 'Eliminar lista de tareas',
    deletePrompt: (title: string, count: number) => {
      if (count === 0) return `Se eliminará «${title}» y no se podrá recuperar.`;
      const tasks = count === 1 ? 'su tarea' : `sus ${count} tareas`;
      return `Se eliminará «${title}» con ${tasks} y no se podrá recuperar.`;
    },
    confirmDelete: 'Eliminar',
  },
  {
    heading: 'Checklists',
    removeList: (title: string) => `Delete the checklist ${title}`,
    removeTask: (text: string) => `Delete the task ${text}`,
    newTaskPlaceholder: 'New task and Enter',
    newTaskIn: (title: string) => `New task in ${title}`,
    newListPlaceholder: 'New checklist and Enter',
    newListLabel: 'Title of the new checklist',
    deleteHeading: 'Delete checklist',
    deletePrompt: (title: string, count: number) => {
      if (count === 0) return `“${title}” will be deleted and cannot be recovered.`;
      const tasks = count === 1 ? 'its task' : `its ${count} tasks`;
      return `“${title}” will be deleted with ${tasks} and cannot be recovered.`;
    },
    confirmDelete: 'Delete',
  },
);
