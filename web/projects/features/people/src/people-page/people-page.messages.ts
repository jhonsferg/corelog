import { defineMessages } from '@corelog/core';

export const PEOPLE_PAGE_MESSAGES = defineMessages(
  {
    title: 'Personas',
    subtitle: (orgName: string) => `Miembros de ${orgName}`,
    searchPlaceholder: 'Buscar por nombre o correo',
    searchAria: 'Buscar personas',
    colPerson: 'Persona',
    colJobTitle: 'Cargo',
    colRole: 'Rol en la organización',
    noOrgTitle: 'Elige una organización',
    noOrgDescription: 'El directorio muestra las personas de la organización activa.',
    noResultsTitle: 'Sin resultados',
    noPeopleTitle: 'Aún no hay personas',
    noResultsDescription: (query: string) => `No hay personas que coincidan con "${query}".`,
    inviteDescription: 'Invita a tus compañeros para verlos aquí.',
  },
  {
    title: 'People',
    subtitle: (orgName: string) => `Members of ${orgName}`,
    searchPlaceholder: 'Search by name or email',
    searchAria: 'Search people',
    colPerson: 'Person',
    colJobTitle: 'Job title',
    colRole: 'Role in the organization',
    noOrgTitle: 'Choose an organization',
    noOrgDescription: 'The directory shows the people of the active organization.',
    noResultsTitle: 'No results',
    noPeopleTitle: 'No people yet',
    noResultsDescription: (query: string) => `No people match "${query}".`,
    inviteDescription: 'Invite your colleagues to see them here.',
  },
);
