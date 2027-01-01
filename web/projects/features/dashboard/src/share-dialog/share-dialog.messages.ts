import { defineMessages } from '@corelog/core';

export const DASHBOARD_SHARE_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Compartir el panel',
    whoHasAccess: 'Quién tiene acceso',
    addAccess: 'Añadir acceso',
    privateEmpty:
      'El panel es privado: solo tú puedes verlo. Añade personas, equipos o proyectos para compartirlo.',
    permissionOf: (name: string) => `Permiso de ${name}`,
    removeAccessOf: (name: string) => `Quitar el acceso de ${name}`,
    shareWith: 'Compartir con',
    target: 'Destino',
    choose: 'Elegir...',
    permission: 'Permiso',
    add: 'Añadir',
    hint: 'Cada persona ve solo las incidencias de los proyectos a los que ya tiene acceso.',
    cancel: 'Cancelar',
    save: 'Guardar',
    types: {
      user: 'Una persona',
      team: 'Un equipo',
      project: 'Un proyecto',
      organization: 'Toda la organización',
    },
    permissions: {
      view: 'Puede ver',
      edit: 'Puede editar',
    },
    kinds: {
      user: 'Persona',
      team: 'Equipo',
      project: 'Proyecto',
      organization: 'Organización',
    },
  },
  {
    heading: 'Share the dashboard',
    whoHasAccess: 'Who has access',
    addAccess: 'Add access',
    privateEmpty:
      'The dashboard is private: only you can see it. Add people, teams or projects to share it.',
    permissionOf: (name: string) => `Permission of ${name}`,
    removeAccessOf: (name: string) => `Remove the access of ${name}`,
    shareWith: 'Share with',
    target: 'Target',
    choose: 'Choose...',
    permission: 'Permission',
    add: 'Add',
    hint: 'Each person sees only the issues of the projects they already have access to.',
    cancel: 'Cancel',
    save: 'Save',
    types: {
      user: 'A person',
      team: 'A team',
      project: 'A project',
      organization: 'The whole organization',
    },
    permissions: {
      view: 'Can view',
      edit: 'Can edit',
    },
    kinds: {
      user: 'Person',
      team: 'Team',
      project: 'Project',
      organization: 'Organization',
    },
  },
);

/** The texts of the dashboard share dialog in the current language. */
export type DashboardShareDialogTexts = typeof DASHBOARD_SHARE_DIALOG_MESSAGES.es;
