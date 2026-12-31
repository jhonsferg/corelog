import { defineMessages } from '@corelog/core';

/** Texts of the project roles page. */
export const PROJECT_ROLES_PAGE_MESSAGES = defineMessages(
  {
    title: 'Qué puede hacer cada rol',
    standardPermissions: 'Este proyecto usa los permisos estándar.',
    customPermissions:
      'Este proyecto tiene permisos personalizados: lo que ves aquí ya los refleja.',
    sectionLabel: 'Roles del proyecto',
    loadFailed: 'No se pudieron cargar los permisos.',
    permissionCount: (total: number) => `${total} permisos`,
    noPermissions: 'Este rol no tiene ningún permiso.',
    note:
      'Además, los propietarios y administradores de la organización tienen permisos sobre todos ' +
      'los proyectos, y quien creó una incidencia o es su responsable puede tener permisos sobre ' +
      'esa incidencia. Eso se ajusta en «Permisos».',
  },
  {
    title: 'What each role can do',
    standardPermissions: 'This project uses the standard permissions.',
    customPermissions:
      'This project has custom permissions: what you see here already reflects them.',
    sectionLabel: 'Project roles',
    loadFailed: 'The permissions could not be loaded.',
    permissionCount: (total: number) => `${total} permissions`,
    noPermissions: 'This role has no permissions.',
    note:
      'Also, the owners and administrators of the organization have permissions on all projects, ' +
      'and whoever created an issue or is its assignee may have permissions on that issue. ' +
      'This is adjusted in "Permissions".',
  },
);
