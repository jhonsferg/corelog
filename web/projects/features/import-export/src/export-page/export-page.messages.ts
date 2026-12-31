import { defineMessages } from '@corelog/core';

export const EXPORT_PAGE_MESSAGES = defineMessages(
  {
    sectionTitle: 'Exportar',
    sectionDescription:
      'Descarga las incidencias del proyecto o una copia completa para guardarla.',
    sectionAria: 'Exportar el proyecto',
    forbiddenTitle: 'No puedes exportar este proyecto',
    forbiddenText: 'Pide a un líder del proyecto que te dé el permiso de exportación.',
    csvTitle: 'Incidencias (CSV)',
    csvText:
      'Una fila por incidencia, lista para abrir en una hoja de cálculo. Solo incluye lo que tú ' +
      'puedes ver.',
    filterLabel: 'Filtro CoreQL',
    optional: 'opcional',
    filterAria: 'Filtro CoreQL de la exportación',
    filterPlaceholder: 'Por ejemplo: statusCategory != done',
    filterHint: 'Sin filtro se exportan todas las incidencias del proyecto.',
    csvDone: (name: string, size: string) => `Se descargó ${name} (${size}).`,
    exportCsv: 'Exportar incidencias (CSV)',
    noCsvPermission: 'No tienes permiso para exportar incidencias.',
    jsonTitle: 'Copia completa del proyecto (JSON)',
    jsonText:
      'Proyecto, incidencias, comentarios, registros de trabajo y vínculos en un solo archivo. Es una ' +
      'copia de seguridad: para recuperarla hace falta un administrador.',
    jsonWarning:
      'En proyectos muy grandes la copia se recorta a un máximo de elementos; si pasa, el archivo lo ' +
      'indica en el campo',
    jsonDone: (name: string, size: string) => `Se descargó ${name} (${size}).`,
    exportJson: 'Descargar copia completa (JSON)',
    noJsonPermission: 'Solo quienes lideran el proyecto pueden descargar la copia completa.',
    tooLarge:
      'El proyecto es demasiado grande para exportarlo de una vez. Usa un filtro para reducir las ' +
      'incidencias.',
    invalidFilter: (fallback: string) => `${fallback} Revisa el filtro CoreQL.`,
    forbidden: 'No tienes permiso para exportar este proyecto.',
  },
  {
    sectionTitle: 'Export',
    sectionDescription: 'Download the project issues or a full copy to keep.',
    sectionAria: 'Export the project',
    forbiddenTitle: "You can't export this project",
    forbiddenText: 'Ask a project lead to give you the export permission.',
    csvTitle: 'Issues (CSV)',
    csvText:
      'One row per issue, ready to open in a spreadsheet. It only includes what you can see.',
    filterLabel: 'CoreQL filter',
    optional: 'optional',
    filterAria: 'CoreQL filter for the export',
    filterPlaceholder: 'For example: statusCategory != done',
    filterHint: 'Without a filter, all the project issues are exported.',
    csvDone: (name: string, size: string) => `Downloaded ${name} (${size}).`,
    exportCsv: 'Export issues (CSV)',
    noCsvPermission: "You don't have permission to export issues.",
    jsonTitle: 'Full project copy (JSON)',
    jsonText:
      'Project, issues, comments, work logs and links in a single file. It is a backup: restoring ' +
      'it requires an administrator.',
    jsonWarning:
      'In very large projects the copy is cut to a maximum number of items; when that happens the ' +
      'file says so in the field',
    jsonDone: (name: string, size: string) => `Downloaded ${name} (${size}).`,
    exportJson: 'Download full copy (JSON)',
    noJsonPermission: 'Only project leads can download the full copy.',
    tooLarge: 'The project is too large to export at once. Use a filter to reduce the issues.',
    invalidFilter: (fallback: string) => `${fallback} Check the CoreQL filter.`,
    forbidden: "You don't have permission to export this project.",
  },
);
