import { defineMessages } from '@corelog/core';

export const TEAM_PAGE_MESSAGES = defineMessages(
  {
    noDescription: 'Sin descripción',
    dataLabel: 'Datos del equipo',
    createdBy: (name: string) => `Creado por ${name}`,
    noCreator: 'No disponible',
    creatorFallback: 'Persona de la organización',
    membersUnavailable: 'Miembros no disponibles',
    notFound: 'Este equipo no existe o no tienes acceso.',
    loadFallback: 'No se pudo cargar el equipo.',
    editTeam: 'Editar equipo',
    deleteTeam: 'Eliminar equipo',
    deleteDescription:
      'Los miembros dejarán de pertenecer a este equipo. Esta acción no se puede deshacer.',
    updated: 'Equipo actualizado',
    deleted: 'Equipo eliminado',
    deleteFallback: 'No se pudo eliminar el equipo',
  },
  {
    noDescription: 'No description',
    dataLabel: 'Team details',
    createdBy: (name: string) => `Created by ${name}`,
    noCreator: 'Not available',
    creatorFallback: 'Person in the organization',
    membersUnavailable: 'Members not available',
    notFound: 'This team does not exist or you do not have access.',
    loadFallback: 'The team could not be loaded.',
    editTeam: 'Edit team',
    deleteTeam: 'Delete team',
    deleteDescription:
      'The members will stop belonging to this team. This action cannot be undone.',
    updated: 'Team updated',
    deleted: 'Team deleted',
    deleteFallback: 'The team could not be deleted',
  },
);
