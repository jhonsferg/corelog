import { defineMessages } from '@corelog/core';

/** Texts of the project issue types page. */
export const PROJECT_ISSUE_TYPES_MESSAGES = defineMessages(
  {
    title: 'Tipos de incidencia',
    choosable: 'Estos son los tipos que se pueden elegir al crear una incidencia en este proyecto.',
    allOrganization:
      'Este proyecto usa todos los tipos de la organización. Desactiva los que no necesites.',
    ariaLabel: 'Tipos de incidencia del proyecto',
    loadFailed: 'No se pudieron cargar los tipos de incidencia.',
    epicLocked: 'La épica está siempre activa.',
    subtaskLocked: 'La subtarea está siempre activa.',
    standardLocked: 'El proyecto necesita al menos un tipo estándar.',
    discard: 'Descartar cambios',
    save: 'Guardar',
    saved: 'Tipos de incidencia del proyecto guardados',
    saveFailed: 'No se pudieron guardar los tipos.',
  },
  {
    title: 'Issue types',
    choosable: 'These are the types that can be chosen when creating an issue in this project.',
    allOrganization:
      'This project uses every type of the organization. Turn off the ones you do not need.',
    ariaLabel: 'Issue types of the project',
    loadFailed: 'The issue types could not be loaded.',
    epicLocked: 'The epic is always active.',
    subtaskLocked: 'The subtask is always active.',
    standardLocked: 'The project needs at least one standard type.',
    discard: 'Discard changes',
    save: 'Save',
    saved: 'Issue types of the project saved',
    saveFailed: 'The types could not be saved.',
  },
);
