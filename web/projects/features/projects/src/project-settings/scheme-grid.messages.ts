import { defineMessages } from '@corelog/core';

/** Texts of the permissions matrix: column names, lock reasons and the rule problems. */
export const SCHEME_GRID_MESSAGES = defineMessages(
  {
    columns: {
      lead: { label: 'Líder', hint: 'Rol de líder del proyecto' },
      contributor: { label: 'Colaborador', hint: 'Rol de colaborador' },
      viewer: { label: 'Observador', hint: 'Rol de observador' },
      org_admin: {
        label: 'Admin. de la organización',
        hint: 'Propietarios y administradores de la organización',
      },
      reporter: { label: 'Quien creó la incidencia', hint: 'Solo aplica sobre cada incidencia' },
      assignee: { label: 'Responsable', hint: 'Solo aplica sobre cada incidencia' },
      watcher: { label: 'Quien la sigue', hint: 'Solo aplica sobre cada incidencia' },
    },
    leadLocked: {
      manage_members: 'El líder siempre puede gestionar a las personas del proyecto.',
      edit_project: 'El líder siempre puede editar el proyecto.',
    },
    problems: {
      manageMembers: 'El líder debe conservar el permiso para gestionar personas.',
      editProject: 'El líder debe conservar el permiso para editar el proyecto.',
      deleteProject:
        'Alguien debe poder eliminar el proyecto: el líder o la administración de la organización.',
      browseProject: 'Algún rol debe poder ver el proyecto.',
    },
  },
  {
    columns: {
      lead: { label: 'Lead', hint: 'Project lead role' },
      contributor: { label: 'Contributor', hint: 'Contributor role' },
      viewer: { label: 'Viewer', hint: 'Viewer role' },
      org_admin: {
        label: 'Organization admin',
        hint: 'Owners and administrators of the organization',
      },
      reporter: { label: 'Issue reporter', hint: 'Only applies to each issue' },
      assignee: { label: 'Assignee', hint: 'Only applies to each issue' },
      watcher: { label: 'Issue watcher', hint: 'Only applies to each issue' },
    },
    leadLocked: {
      manage_members: 'The lead can always manage the people of the project.',
      edit_project: 'The lead can always edit the project.',
    },
    problems: {
      manageMembers: 'The lead must keep the permission to manage people.',
      editProject: 'The lead must keep the permission to edit the project.',
      deleteProject:
        'Someone must be able to delete the project: the lead or the organization administration.',
      browseProject: 'Some role must be able to view the project.',
    },
  },
);

/** The matrix texts in the language in use. */
export type SchemeGridCopy = typeof SCHEME_GRID_MESSAGES.es;
