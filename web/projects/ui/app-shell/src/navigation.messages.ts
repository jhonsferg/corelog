import { defineMessages } from '@corelog/core';

/** Texts of the navigation: menus, sidebars, the shell chrome and the rows of the top menus. */
export const NAV_MESSAGES = defineMessages(
  {
    viewAll: 'Ver todos',
    viewAllTargets: {
      projects: 'los proyectos',
      filters: 'las incidencias',
      dashboards: 'los paneles',
      teams: 'los equipos',
    },
    labels: {
      projects: 'Proyectos',
      filters: 'Filtros',
      dashboards: 'Paneles',
      teams: 'Equipos',
      people: 'Ver personas',
      'org-settings': 'Configuración',
      'org-members': 'Miembros',
      'org-catalogs': 'Incidencias',
      'org-statuses': 'Estados',
      'org-invitations': 'Invitaciones',
      'org-legal': 'Documentos legales',
      profile: 'General',
      security: 'Seguridad',
      notifications: 'Notificaciones',
      appearance: 'Apariencia',
      tokens: 'Tokens de acceso',
      privacy: 'Privacidad',
    },
    sidebarTitles: {
      project: 'Proyecto',
      'org-admin': 'Organización',
      profile: 'Mi cuenta',
    },
    sections: {
      favorites: 'Destacados',
      recent: 'Recientes',
      dashboards: 'Tus paneles',
      teams: 'Tus equipos',
      summary: 'Mi resumen',
    },
    empty: {
      starred: 'Marca un proyecto con la estrella para tenerlo aquí.',
      recentProjects: 'Aún no has visitado proyectos',
      recentIssues: 'Aún no has visitado incidencias.',
      teams: 'Aún no perteneces a equipos.',
    },
    create: { project: 'Crear proyecto', team: 'Crear equipo' },
    persons: { one: 'persona', many: 'personas' },
    project: {
      archived: 'Archivado',
      star: 'Marcar como favorito',
      unstar: 'Quitar de favoritos',
      starNamed: (name: string) => `Marcar como favorito ${name}`,
      unstarNamed: (name: string) => `Quitar de favoritos ${name}`,
    },
    shell: {
      navigation: 'Navegación',
      mobileNavigation: 'Navegación móvil',
      sidebarNavigation: (title: string) => `Navegación: ${title}`,
      organization: 'Organización',
      explore: 'Explorar',
      closeNavigation: 'Cerrar navegación',
      openNavigation: 'Abrir menú de navegación',
      main: 'Principal',
      create: 'Crear',
      notes: 'Mis apuntes',
      moreOptions: 'Más opciones',
      loading: 'Cargando',
      loadingProject: 'Cargando proyecto',
      expandSidebar: 'Expandir menú lateral',
      collapseSidebar: 'Contraer menú lateral',
      collapseMenu: 'Contraer menú',
    },
  },
  {
    viewAll: 'View all',
    viewAllTargets: {
      projects: 'projects',
      filters: 'issues',
      dashboards: 'dashboards',
      teams: 'teams',
    },
    labels: {
      projects: 'Projects',
      filters: 'Filters',
      dashboards: 'Dashboards',
      teams: 'Teams',
      people: 'View people',
      'org-settings': 'Settings',
      'org-members': 'Members',
      'org-catalogs': 'Issue catalogs',
      'org-statuses': 'Statuses',
      'org-invitations': 'Invitations',
      'org-legal': 'Legal documents',
      profile: 'General',
      security: 'Security',
      notifications: 'Notifications',
      appearance: 'Appearance',
      tokens: 'Access tokens',
      privacy: 'Privacy',
    },
    sidebarTitles: {
      project: 'Project',
      'org-admin': 'Organization',
      profile: 'My account',
    },
    sections: {
      favorites: 'Starred',
      recent: 'Recent',
      dashboards: 'Your dashboards',
      teams: 'Your teams',
      summary: 'My summary',
    },
    empty: {
      starred: 'Star a project to keep it here.',
      recentProjects: 'You have not visited any projects yet',
      recentIssues: 'You have not visited any issues yet.',
      teams: 'You do not belong to any teams yet.',
    },
    create: { project: 'Create project', team: 'Create team' },
    persons: { one: 'person', many: 'people' },
    project: {
      archived: 'Archived',
      star: 'Add to favorites',
      unstar: 'Remove from favorites',
      starNamed: (name: string) => `Add ${name} to favorites`,
      unstarNamed: (name: string) => `Remove ${name} from favorites`,
    },
    shell: {
      navigation: 'Navigation',
      mobileNavigation: 'Mobile navigation',
      sidebarNavigation: (title: string) => `Navigation: ${title}`,
      organization: 'Organization',
      explore: 'Explore',
      closeNavigation: 'Close navigation',
      openNavigation: 'Open navigation menu',
      main: 'Main',
      create: 'Create',
      notes: 'My notes',
      moreOptions: 'More options',
      loading: 'Loading',
      loadingProject: 'Loading project',
      expandSidebar: 'Expand side menu',
      collapseSidebar: 'Collapse side menu',
      collapseMenu: 'Collapse menu',
    },
  },
);

/** The texts of the navigation in the current language. */
export type NavTexts = typeof NAV_MESSAGES.es;

/**
 * Label of a navigation entry in the current language. Keys the texts do not know (for instance a
 * custom menu of an application) keep the label they were given.
 */
export function navLabel(
  table: Readonly<Record<string, string>>,
  key: string,
  label: string,
): string {
  return table[key] ?? label;
}
