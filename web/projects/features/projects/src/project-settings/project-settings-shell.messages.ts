import { defineMessages } from '@corelog/core';

/** Texts of the project settings frame: title, notices and the section menu. */
export const PROJECT_SETTINGS_SHELL_MESSAGES = defineMessages(
  {
    forbiddenTitle: 'No tienes acceso a la configuración',
    forbiddenDescription:
      'La configuración del proyecto es para quienes trabajan en él. Pide a un líder del proyecto que te cambie el rol si la necesitas.',
    title: 'Configuración',
    subtitle: 'Detalles, personas, roles y permisos de este proyecto.',
    readOnlyLabel: 'Solo lectura',
    readOnlyText:
      'Puedes ver la configuración, pero solo los líderes del proyecto pueden cambiarla.',
    archivedLabel: 'Proyecto archivado',
    archivedText:
      'Está en solo lectura. Restáuralo desde «Zona de peligro» para volver a editarlo.',
    menuLabel: 'Secciones de la configuración',
    sections: {
      details: 'Detalles',
      access: 'Acceso',
      roles: 'Roles',
      permissions: 'Permisos',
      'issue-types': 'Tipos de incidencia',
      versions: 'Versiones',
      components: 'Componentes',
      fields: 'Campos',
      workflow: 'Flujo de trabajo',
      notifications: 'Notificaciones',
      automation: 'Automatización',
      integrations: 'Integraciones',
      import: 'Importar',
      export: 'Exportar',
      danger: 'Zona de peligro',
    },
  },
  {
    forbiddenTitle: 'You do not have access to the settings',
    forbiddenDescription:
      'The project settings are for the people who work on it. Ask a project lead to change your role if you need them.',
    title: 'Settings',
    subtitle: 'Details, people, roles and permissions of this project.',
    readOnlyLabel: 'Read only',
    readOnlyText: 'You can see the settings, but only the project leads can change them.',
    archivedLabel: 'Project archived',
    archivedText: 'It is read-only. Restore it from "Danger zone" to edit it again.',
    menuLabel: 'Settings sections',
    sections: {
      details: 'Details',
      access: 'Access',
      roles: 'Roles',
      permissions: 'Permissions',
      'issue-types': 'Issue types',
      versions: 'Versions',
      components: 'Components',
      fields: 'Fields',
      workflow: 'Workflow',
      notifications: 'Notifications',
      automation: 'Automation',
      integrations: 'Integrations',
      import: 'Import',
      export: 'Export',
      danger: 'Danger zone',
    },
  },
);
