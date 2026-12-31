import { defineMessages } from '@corelog/core';

export const NEW_ISSUE_PAGE_MESSAGES = defineMessages(
  {
    title: 'Nueva incidencia',
    subtitle: 'Registra un problema o una tarea para tu equipo.',
    createFailed: 'No se pudo crear la incidencia',
    created: (key: string) => `Incidencia ${key} creada`,
    assignFailed: 'La incidencia se creó, pero no se pudo asignar.',
  },
  {
    title: 'New issue',
    subtitle: 'Record a problem or a task for your team.',
    createFailed: 'The issue could not be created',
    created: (key: string) => `Issue ${key} created`,
    assignFailed: 'The issue was created, but it could not be assigned.',
  },
);
