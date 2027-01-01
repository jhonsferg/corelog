import { defineMessages } from '@corelog/core';

export const FILTER_SHARE_MESSAGES = defineMessages(
  {
    heading: 'Compartir filtro',
    searchLabel: 'Buscar personas, equipos o proyectos',
    organizationButton: 'Toda la organización',
    resultsLabel: 'Resultados',
    emptyNote: 'Este filtro no está compartido. Solo tú puedes verlo.',
    sharedWithLabel: 'Compartido con',
    permissionOf: (name: string) => `Permiso de ${name}`,
    stopSharing: (name: string) => `Dejar de compartir con ${name}`,
    types: {
      user: 'Persona',
      team: 'Equipo',
      project: 'Proyecto',
      organization: 'Organización',
    },
    permissions: {
      view: 'Puede ver',
      edit: 'Puede editar',
    },
    cancel: 'Cancelar',
    save: 'Guardar',
    shared: 'Filtro compartido',
  },
  {
    heading: 'Share filter',
    searchLabel: 'Search people, teams or projects',
    organizationButton: 'Whole organization',
    resultsLabel: 'Results',
    emptyNote: 'This filter is not shared. Only you can see it.',
    sharedWithLabel: 'Shared with',
    permissionOf: (name: string) => `Permission of ${name}`,
    stopSharing: (name: string) => `Stop sharing with ${name}`,
    types: {
      user: 'Person',
      team: 'Team',
      project: 'Project',
      organization: 'Organization',
    },
    permissions: {
      view: 'Can view',
      edit: 'Can edit',
    },
    cancel: 'Cancel',
    save: 'Save',
    shared: 'Filter shared',
  },
);
