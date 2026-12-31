import { defineMessages } from '@corelog/core';

export const TEAM_FORM_MODAL_MESSAGES = defineMessages(
  {
    subtitle: 'Los equipos agrupan a las personas que trabajan juntas.',
    nameLabel: 'Nombre del equipo',
    nameHelp: 'Entre 2 y 120 caracteres.',
    nameLength: 'El nombre debe tener entre 2 y 120 caracteres.',
    nameTaken: 'Ya existe un equipo con ese nombre en la organización.',
    descriptionLabel: 'Descripción',
    descriptionLength: 'La descripción no puede superar 500 caracteres.',
    colorLabel: 'Color del equipo',
    cancel: 'Cancelar',
    save: 'Guardar',
    saveFallback: 'No se pudo guardar el equipo.',
  },
  {
    subtitle: 'Teams group the people who work together.',
    nameLabel: 'Team name',
    nameHelp: 'Between 2 and 120 characters.',
    nameLength: 'The name must be between 2 and 120 characters.',
    nameTaken: 'A team with that name already exists in the organization.',
    descriptionLabel: 'Description',
    descriptionLength: 'The description cannot exceed 500 characters.',
    colorLabel: 'Team color',
    cancel: 'Cancel',
    save: 'Save',
    saveFallback: 'The team could not be saved.',
  },
);
