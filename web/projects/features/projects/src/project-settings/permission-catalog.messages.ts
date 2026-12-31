import { defineMessages } from '@corelog/core';

/** Names and explanations of the project permissions, for the matrix and the roles page. */
export const PERMISSION_CATALOG_MESSAGES = defineMessages(
  {
    groups: {
      project: 'Proyecto',
      issues: 'Incidencias',
      comments: 'Comentarios y adjuntos',
      follow: 'Seguimiento y tiempo',
      planning: 'Tablero y planificación',
    },
    other: 'Otros permisos',
    copy: {
      browse_project: {
        label: 'Ver el proyecto',
        description: 'Abrir el proyecto y ver sus incidencias.',
      },
      view_reports: {
        label: 'Ver reportes',
        description: 'Consultar los reportes y métricas del proyecto.',
      },
      export_issues: {
        label: 'Exportar incidencias',
        description: 'Descargar las incidencias en un archivo.',
      },
      edit_project: {
        label: 'Editar el proyecto',
        description: 'Cambiar nombre, descripción, apariencia y permisos, y archivar el proyecto.',
      },
      manage_members: {
        label: 'Gestionar personas',
        description: 'Agregar y quitar personas y equipos, y cambiar sus roles.',
      },
      delete_project: {
        label: 'Eliminar el proyecto',
        description: 'Eliminar el proyecto de forma definitiva.',
      },
      create_issue: { label: 'Crear incidencias', description: 'Dar de alta incidencias nuevas.' },
      edit_issue: {
        label: 'Editar incidencias',
        description: 'Cambiar los campos de cualquier incidencia.',
      },
      edit_own_issue: {
        label: 'Editar las propias',
        description: 'Editar las incidencias que la persona creó.',
      },
      delete_issue: {
        label: 'Eliminar incidencias',
        description: 'Borrar incidencias del proyecto.',
      },
      assign_issue: {
        label: 'Asignar incidencias',
        description: 'Elegir quién se encarga de una incidencia.',
      },
      transition_issue: {
        label: 'Cambiar de estado',
        description: 'Mover una incidencia por el flujo de trabajo.',
      },
      link_issue: {
        label: 'Vincular incidencias',
        description: 'Relacionar una incidencia con otra.',
      },
      bulk_change: {
        label: 'Cambios en lote',
        description: 'Editar varias incidencias a la vez.',
      },
      comment_issue: { label: 'Comentar', description: 'Escribir comentarios en las incidencias.' },
      edit_own_comment: {
        label: 'Editar sus comentarios',
        description: 'Corregir los comentarios propios.',
      },
      delete_own_comment: {
        label: 'Borrar sus comentarios',
        description: 'Eliminar los comentarios propios.',
      },
      manage_comments: {
        label: 'Moderar comentarios',
        description: 'Editar o borrar los comentarios de otras personas.',
      },
      add_attachment: {
        label: 'Adjuntar archivos',
        description: 'Subir archivos a las incidencias.',
      },
      delete_own_attachment: {
        label: 'Borrar sus adjuntos',
        description: 'Quitar los archivos que subió la persona.',
      },
      manage_attachments: {
        label: 'Gestionar adjuntos',
        description: 'Quitar los archivos que subieron otras personas.',
      },
      watch_issue: {
        label: 'Seguir incidencias',
        description: 'Recibir avisos de una incidencia.',
      },
      vote_issue: {
        label: 'Votar incidencias',
        description: 'Marcar las incidencias que importan.',
      },
      log_work: {
        label: 'Registrar tiempo',
        description: 'Anotar el tiempo trabajado en una incidencia.',
      },
      manage_worklogs: {
        label: 'Gestionar registros de tiempo',
        description: 'Editar o borrar el tiempo registrado por otras personas.',
      },
      move_cards: { label: 'Mover tarjetas', description: 'Reordenar el tablero y el backlog.' },
      manage_board: {
        label: 'Configurar el tablero',
        description: 'Editar columnas y límites de trabajo en curso.',
      },
      manage_sprints: {
        label: 'Planificar sprints',
        description: 'Crear, iniciar y cerrar sprints.',
      },
      manage_versions: { label: 'Gestionar versiones', description: 'Crear y publicar versiones.' },
      manage_components: {
        label: 'Gestionar componentes',
        description: 'Crear y editar los componentes del proyecto.',
      },
      manage_workflow: {
        label: 'Gestionar el flujo',
        description: 'Definir los estados y transiciones permitidas.',
      },
      manage_automation: {
        label: 'Gestionar automatizaciones',
        description: 'Crear y editar reglas automáticas.',
      },
    },
  },
  {
    groups: {
      project: 'Project',
      issues: 'Issues',
      comments: 'Comments and attachments',
      follow: 'Following and time',
      planning: 'Board and planning',
    },
    other: 'Other permissions',
    copy: {
      browse_project: {
        label: 'View the project',
        description: 'Open the project and see its issues.',
      },
      view_reports: {
        label: 'View reports',
        description: 'Check the reports and metrics of the project.',
      },
      export_issues: {
        label: 'Export issues',
        description: 'Download the issues in a file.',
      },
      edit_project: {
        label: 'Edit the project',
        description:
          'Change the name, description, appearance and permissions, and archive the project.',
      },
      manage_members: {
        label: 'Manage people',
        description: 'Add and remove people and teams, and change their roles.',
      },
      delete_project: {
        label: 'Delete the project',
        description: 'Delete the project permanently.',
      },
      create_issue: { label: 'Create issues', description: 'Create new issues.' },
      edit_issue: {
        label: 'Edit issues',
        description: 'Change the fields of any issue.',
      },
      edit_own_issue: {
        label: 'Edit their own',
        description: 'Edit the issues the person created.',
      },
      delete_issue: { label: 'Delete issues', description: 'Delete issues of the project.' },
      assign_issue: {
        label: 'Assign issues',
        description: 'Choose who takes care of an issue.',
      },
      transition_issue: {
        label: 'Change status',
        description: 'Move an issue through the workflow.',
      },
      link_issue: {
        label: 'Link issues',
        description: 'Relate an issue to another one.',
      },
      bulk_change: { label: 'Bulk changes', description: 'Edit several issues at once.' },
      comment_issue: { label: 'Comment', description: 'Write comments on issues.' },
      edit_own_comment: {
        label: 'Edit their comments',
        description: 'Correct their own comments.',
      },
      delete_own_comment: {
        label: 'Delete their comments',
        description: 'Delete their own comments.',
      },
      manage_comments: {
        label: 'Moderate comments',
        description: 'Edit or delete the comments of other people.',
      },
      add_attachment: { label: 'Attach files', description: 'Upload files to issues.' },
      delete_own_attachment: {
        label: 'Delete their attachments',
        description: 'Remove the files the person uploaded.',
      },
      manage_attachments: {
        label: 'Manage attachments',
        description: 'Remove the files other people uploaded.',
      },
      watch_issue: { label: 'Follow issues', description: 'Receive notices about an issue.' },
      vote_issue: { label: 'Vote on issues', description: 'Mark the issues that matter.' },
      log_work: {
        label: 'Log time',
        description: 'Record the time worked on an issue.',
      },
      manage_worklogs: {
        label: 'Manage time logs',
        description: 'Edit or delete the time logged by other people.',
      },
      move_cards: { label: 'Move cards', description: 'Reorder the board and the backlog.' },
      manage_board: {
        label: 'Configure the board',
        description: 'Edit columns and work-in-progress limits.',
      },
      manage_sprints: { label: 'Plan sprints', description: 'Create, start and close sprints.' },
      manage_versions: { label: 'Manage versions', description: 'Create and publish versions.' },
      manage_components: {
        label: 'Manage components',
        description: 'Create and edit the components of the project.',
      },
      manage_workflow: {
        label: 'Manage the workflow',
        description: 'Define the statuses and allowed transitions.',
      },
      manage_automation: {
        label: 'Manage automations',
        description: 'Create and edit automatic rules.',
      },
    },
  },
);

/** The permission texts in the language in use. */
export type PermissionCatalogCopy = typeof PERMISSION_CATALOG_MESSAGES.es;
