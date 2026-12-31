import { defineMessages } from '@corelog/core';

/** Texts of the project danger zone: archive, restore and delete. */
export const PROJECT_DANGER_PAGE_MESSAGES = defineMessages(
  {
    restoreTitle: 'Restaurar el proyecto',
    archiveTitle: 'Archivar el proyecto',
    restoreDescription: 'El proyecto está archivado y en solo lectura.',
    archiveDescription: 'Pausa el proyecto sin perder nada de lo que contiene.',
    archiveSectionLabel: 'Archivar o restaurar',
    restoreBody:
      'Al restaurarlo, el equipo vuelve a poder crear y editar incidencias, mover el tablero y ' +
      'cambiar la configuración. Todo está como lo dejaron.',
    archiveBody:
      'Un proyecto archivado deja de mostrarse en las listas normales y queda en solo lectura: ' +
      'nadie puede crear ni editar incidencias. Sus incidencias, comentarios y archivos se ' +
      'conservan y puedes restaurarlo cuando quieras.',
    restoreProject: 'Restaurar proyecto',
    archiveProject: 'Archivar proyecto',
    leadsOnly: 'Solo los líderes pueden archivar o restaurar el proyecto.',
    deleteTitle: 'Eliminar el proyecto',
    deleteDescription: 'Esta acción no se puede deshacer.',
    deleteSectionLabel: 'Eliminar',
    deleteBody:
      'Se elimina el proyecto y deja de estar disponible para todas las personas. Si solo quieres ' +
      'dejarlo de lado por un tiempo, es mejor archivarlo.',
    deleteProject: 'Eliminar proyecto',
    noDeletePermission: 'No tienes permiso para eliminar este proyecto.',
    restoreQuestion: '¿Restaurar el proyecto?',
    archiveQuestion: '¿Archivar el proyecto?',
    restoreConfirmDescription:
      'El equipo podrá volver a editar el proyecto y trabajar en sus incidencias.',
    archiveConfirmDescription:
      'El proyecto quedará en solo lectura y saldrá de las listas normales. Puedes restaurarlo cuando quieras.',
    restore: 'Restaurar',
    archive: 'Archivar',
    deleteConfirmDescription: (name: string) =>
      `Se eliminará ${name} para todas las personas. Esta acción no se puede deshacer.`,
    archivedToast: 'Proyecto archivado',
    restoredToast: 'Proyecto restaurado',
    deletedToast: (name: string) => `El proyecto ${name} se eliminó`,
    archiveFailed: 'No se pudo archivar el proyecto.',
    restoreFailed: 'No se pudo restaurar el proyecto.',
    deleteFailed: 'No se pudo eliminar el proyecto.',
  },
  {
    restoreTitle: 'Restore the project',
    archiveTitle: 'Archive the project',
    restoreDescription: 'The project is archived and read-only.',
    archiveDescription: 'Pauses the project without losing anything it contains.',
    archiveSectionLabel: 'Archive or restore',
    restoreBody:
      'When restored, the team can create and edit issues again, move the board and change ' +
      'the settings. Everything is as they left it.',
    archiveBody:
      'An archived project stops showing in the normal lists and becomes read-only: nobody can ' +
      'create or edit issues. Its issues, comments and files are kept, and you can restore it ' +
      'whenever you want.',
    restoreProject: 'Restore project',
    archiveProject: 'Archive project',
    leadsOnly: 'Only leads can archive or restore the project.',
    deleteTitle: 'Delete the project',
    deleteDescription: 'This action cannot be undone.',
    deleteSectionLabel: 'Delete',
    deleteBody:
      'The project is deleted and stops being available to everyone. If you only want to set it ' +
      'aside for a while, it is better to archive it.',
    deleteProject: 'Delete project',
    noDeletePermission: 'You do not have permission to delete this project.',
    restoreQuestion: 'Restore the project?',
    archiveQuestion: 'Archive the project?',
    restoreConfirmDescription:
      'The team will be able to edit the project and work on its issues again.',
    archiveConfirmDescription:
      'The project will become read-only and leave the normal lists. You can restore it whenever you want.',
    restore: 'Restore',
    archive: 'Archive',
    deleteConfirmDescription: (name: string) =>
      `${name} will be deleted for everyone. This action cannot be undone.`,
    archivedToast: 'Project archived',
    restoredToast: 'Project restored',
    deletedToast: (name: string) => `The project ${name} was deleted`,
    archiveFailed: 'The project could not be archived.',
    restoreFailed: 'The project could not be restored.',
    deleteFailed: 'The project could not be deleted.',
  },
);
