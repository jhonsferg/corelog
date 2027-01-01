import { inject } from '@angular/core';
import { type ResolveFn } from '@angular/router';
import { LanguageService, defineMessages } from '@corelog/core';

/** Page titles of the project routes, shown in the browser tab. */
export const PROJECT_ROUTE_MESSAGES = defineMessages(
  {
    projects: 'Proyectos',
    newProject: 'Nuevo proyecto',
    settings: 'Configuración',
    details: 'Detalles del proyecto',
    access: 'Acceso al proyecto',
    roles: 'Roles del proyecto',
    permissions: 'Permisos del proyecto',
    issueTypes: 'Tipos de incidencia',
    versions: 'Versiones',
    components: 'Componentes',
    fields: 'Campos',
    danger: 'Zona de peligro',
  },
  {
    projects: 'Projects',
    newProject: 'New project',
    settings: 'Settings',
    details: 'Project details',
    access: 'Project access',
    roles: 'Project roles',
    permissions: 'Project permissions',
    issueTypes: 'Issue types',
    versions: 'Versions',
    components: 'Components',
    fields: 'Fields',
    danger: 'Danger zone',
  },
);

/** Title of a route in the language in use when the route is opened. */
export function routeTitle(
  pick: (copy: typeof PROJECT_ROUTE_MESSAGES.es) => string,
): ResolveFn<string> {
  return () => {
    const languages = inject(LanguageService);
    return pick(PROJECT_ROUTE_MESSAGES[languages.language()]);
  };
}
