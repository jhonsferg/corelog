import { defineMessages } from '@corelog/core';

export const TEAMS_PAGE_MESSAGES = defineMessages(
  {
    title: 'Equipos',
    subtitle: 'Agrupa a las personas de la organización y administra sus equipos.',
    search: 'Buscar equipos',
    create: 'Crear equipo',
    newTeam: 'Nuevo equipo',
    loading: 'Cargando equipos',
    errorFallback: 'No se pudieron cargar los equipos.',
    emptyTitle: 'Aún no hay equipos',
    emptyCanCreate: 'Crea el primer equipo para agrupar a las personas de la organización.',
    emptyCannotCreate: 'Pide a un administrador de la organización que cree un equipo.',
    noMatchTitle: 'Ningún equipo coincide con la búsqueda',
    noMatchDescription: 'Prueba con otro nombre o descripción.',
    created: 'Equipo creado',
  },
  {
    title: 'Teams',
    subtitle: 'Group the people of the organization and manage their teams.',
    search: 'Search teams',
    create: 'Create team',
    newTeam: 'New team',
    loading: 'Loading teams',
    errorFallback: 'The teams could not be loaded.',
    emptyTitle: 'There are no teams yet',
    emptyCanCreate: 'Create the first team to group the people of the organization.',
    emptyCannotCreate: 'Ask an administrator of the organization to create a team.',
    noMatchTitle: 'No team matches the search',
    noMatchDescription: 'Try another name or description.',
    created: 'Team created',
  },
);
