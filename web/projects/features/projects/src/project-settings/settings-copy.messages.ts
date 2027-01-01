import { defineMessages } from '@corelog/core';

/** Texts shared by the project settings screens: role names, role summaries and request errors. */
export const SETTINGS_COPY_MESSAGES = defineMessages(
  {
    roleLabels: {
      lead: 'Líder',
      contributor: 'Colaborador',
      viewer: 'Observador',
    },
    roleSummaries: {
      lead: 'Dirige el proyecto: lo configura y gestiona a las personas.',
      contributor: 'Trabaja en las incidencias del proyecto.',
      viewer: 'Consulta el proyecto y sigue las incidencias, sin editar.',
    },
    forbidden: 'No tienes permiso para hacer este cambio en el proyecto.',
    unknownPerson: 'Persona de la organización',
    errors: {
      'project.last_lead':
        'El proyecto debe conservar al menos un líder. Nombra a otro líder antes de cambiar o quitar a esta persona.',
      'project.archived': 'El proyecto está archivado. Restáuralo para poder hacer cambios.',
      'project.user_not_in_org': 'Esa persona no pertenece a la organización del proyecto.',
      'project.user_not_found': 'No se encontró a esa persona.',
      'project.team_not_in_org': 'Ese equipo no pertenece a la organización del proyecto.',
      'project.team_grant_not_found': 'Ese equipo ya no tiene acceso al proyecto.',
      'project.confirmation_mismatch': 'El nombre escrito no coincide con el del proyecto.',
      'project.already_archived': 'El proyecto ya estaba archivado.',
      'project.not_archived': 'El proyecto no estaba archivado.',
      'project.not_found': 'El proyecto no existe o no tienes acceso a él.',
    },
  },
  {
    roleLabels: {
      lead: 'Lead',
      contributor: 'Contributor',
      viewer: 'Viewer',
    },
    roleSummaries: {
      lead: 'Runs the project: configures it and manages its people.',
      contributor: 'Works on the project issues.',
      viewer: 'Views the project and follows its issues, without editing.',
    },
    forbidden: 'You do not have permission to make this change in the project.',
    unknownPerson: 'Person of the organization',
    errors: {
      'project.last_lead':
        'The project must keep at least one lead. Name another lead before changing or removing this person.',
      'project.archived': 'The project is archived. Restore it to make changes.',
      'project.user_not_in_org': 'That person does not belong to the project organization.',
      'project.user_not_found': 'That person was not found.',
      'project.team_not_in_org': 'That team does not belong to the project organization.',
      'project.team_grant_not_found': 'That team no longer has access to the project.',
      'project.confirmation_mismatch': 'The typed name does not match the project name.',
      'project.already_archived': 'The project was already archived.',
      'project.not_archived': 'The project was not archived.',
      'project.not_found': 'The project does not exist or you do not have access to it.',
    },
  },
);

/** The texts of the settings screens in the language in use. */
export type SettingsCopy = typeof SETTINGS_COPY_MESSAGES.es;
