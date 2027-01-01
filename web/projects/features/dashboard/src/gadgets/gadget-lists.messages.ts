import { defineMessages } from '@corelog/core';

export const GADGET_LISTS_MESSAGES = defineMessages(
  {
    noActivity: 'Aún no hay actividad',
    noActivityDescription: 'Los cambios en las incidencias de tus proyectos aparecerán aquí.',
    activityAria: 'Actividad reciente',
    noProjects: 'Aún no has abierto proyectos',
    noProjectsDescription: 'Los proyectos que visites aparecerán aquí.',
    projectsAria: 'Proyectos recientes',
    viewed: (when: string) => `visto ${when}`,
    noFavorites: 'Aún no tienes favoritos',
    noFavoritesDescription:
      'Marca con una estrella proyectos, filtros o paneles para tenerlos aquí.',
    favoritesAria: 'Favoritos',
    noUpcoming: 'Nada en los próximos días',
    noUpcomingDescription:
      'Los eventos del calendario y las fechas de tus sprints aparecerán aquí.',
    upcomingAria: 'Próximos eventos',
    kinds: {
      sprint_end: 'Fin de sprint',
      sprint_start: 'Inicio de sprint',
      due: 'Vencimiento',
      event: 'Evento',
      version_release: 'Versión',
    },
  },
  {
    noActivity: 'There is no activity yet',
    noActivityDescription: 'Changes to the issues of your projects will appear here.',
    activityAria: 'Recent activity',
    noProjects: 'You have not opened any projects yet',
    noProjectsDescription: 'The projects you visit will appear here.',
    projectsAria: 'Recent projects',
    viewed: (when: string) => `viewed ${when}`,
    noFavorites: 'You have no favorites yet',
    noFavoritesDescription: 'Star projects, filters or dashboards to have them here.',
    favoritesAria: 'Favorites',
    noUpcoming: 'Nothing in the next few days',
    noUpcomingDescription: 'Calendar events and your sprint dates will appear here.',
    upcomingAria: 'Upcoming events',
    kinds: {
      sprint_end: 'Sprint end',
      sprint_start: 'Sprint start',
      due: 'Due date',
      event: 'Event',
      version_release: 'Version',
    },
  },
);
