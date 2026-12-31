import { defineMessages } from '@corelog/core';

export const PERSON_PAGE_MESSAGES = defineMessages(
  {
    loadFailed: 'No se pudo cargar la persona.',
    notFoundTitle: 'Persona no encontrada',
    notFoundDescription:
      'Esta persona no forma parte de la organización activa o ya no existe.',
    crumbPeople: 'Personas',
    loadingAria: 'Cargando persona',
    teamsSide: 'Equipos de la persona',
    cardAria: (name: string) => `Ficha de ${name}`,
    jobTitle: 'Cargo',
    department: 'Departamento',
    timezone: 'Zona horaria',
    joinedAt: 'Se unió',
    backToDirectory: 'Volver al directorio',
    teams: 'Equipos',
    teamsFailed: 'No se pudieron cargar los equipos.',
    noTeams: 'Sin equipos.',
  },
  {
    loadFailed: 'The person could not be loaded.',
    notFoundTitle: 'Person not found',
    notFoundDescription:
      'This person is not part of the active organization or no longer exists.',
    crumbPeople: 'People',
    loadingAria: 'Loading person',
    teamsSide: "The person's teams",
    cardAria: (name: string) => `Profile of ${name}`,
    jobTitle: 'Job title',
    department: 'Department',
    timezone: 'Time zone',
    joinedAt: 'Joined',
    backToDirectory: 'Back to the directory',
    teams: 'Teams',
    teamsFailed: 'The teams could not be loaded.',
    noTeams: 'No teams.',
  },
);
