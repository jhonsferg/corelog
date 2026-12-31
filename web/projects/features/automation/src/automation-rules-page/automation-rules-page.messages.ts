import { defineMessages } from '@corelog/core';

export const AUTOMATION_RULES_PAGE_MESSAGES = defineMessages(
  {
    sectionTitle: 'Automatización',
    sectionDescription:
      'Reglas que actúan solas: cuando pasa algo en el proyecto, hacen lo que les indiques.',
    sectionAria: 'Reglas de automatización',
    createRule: 'Crear regla',
    forbiddenTitle: 'No puedes gestionar automatizaciones',
    forbiddenDescription:
      'Esta sección es para quienes lideran el proyecto. Pide a un líder que te dé el permiso si ' +
      'lo necesitas.',
    loadError: 'No se pudieron cargar las reglas.',
    emptyTitle: 'Aún no hay reglas',
    emptyDescription:
      'Automatiza tareas repetitivas: asignar, comentar, etiquetar o mover incidencias sin hacerlo ' +
      'a mano.',
    switchAria: (name: string, enabled: boolean) =>
      `Regla ${name}${enabled ? ' activa' : ' desactivada'}`,
    active: 'Activa',
    inactive: 'Desactivada',
    runCount: 'Ejecuciones',
    lastRun: 'Última ejecución',
    never: 'Nunca',
    version: 'Versión',
    history: 'Historial',
    edit: 'Editar',
    editNamed: (name: string) => `Editar la regla ${name}`,
    view: 'Ver',
    duplicate: 'Duplicar',
    remove: 'Eliminar',
    deleteTitle: (name: string) => `¿Eliminar la regla «${name}»?`,
    deleteDescription:
      'La regla y su historial de ejecuciones se eliminan. No se puede deshacer.',
    deleteConfirm: 'Eliminar regla',
    duplicated: (name: string) => `Se creó «${name}», desactivada.`,
    deleted: (name: string) => `Se eliminó la regla «${name}».`,
  },
  {
    sectionTitle: 'Automation',
    sectionDescription:
      'Rules that act on their own: when something happens in the project, they do what you tell them.',
    sectionAria: 'Automation rules',
    createRule: 'Create rule',
    forbiddenTitle: "You can't manage automations",
    forbiddenDescription:
      'This section is for the project leads. Ask a lead to give you the permission if you need it.',
    loadError: 'The rules could not be loaded.',
    emptyTitle: 'No rules yet',
    emptyDescription:
      'Automate repetitive tasks: assign, comment, label or move issues without doing it by hand.',
    switchAria: (name: string, enabled: boolean) =>
      `Rule ${name}${enabled ? ' active' : ' inactive'}`,
    active: 'Active',
    inactive: 'Inactive',
    runCount: 'Runs',
    lastRun: 'Last run',
    never: 'Never',
    version: 'Version',
    history: 'History',
    edit: 'Edit',
    editNamed: (name: string) => `Edit the rule ${name}`,
    view: 'View',
    duplicate: 'Duplicate',
    remove: 'Delete',
    deleteTitle: (name: string) => `Delete the rule «${name}»?`,
    deleteDescription: 'The rule and its run history are deleted. This cannot be undone.',
    deleteConfirm: 'Delete rule',
    duplicated: (name: string) => `«${name}» was created, turned off.`,
    deleted: (name: string) => `The rule «${name}» was deleted.`,
  },
);
