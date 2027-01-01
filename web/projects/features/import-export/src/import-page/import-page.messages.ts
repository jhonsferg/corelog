import { defineMessages } from '@corelog/core';

export const IMPORT_PAGE_MESSAGES = defineMessages(
  {
    sectionTitle: 'Importar incidencias',
    sectionDescription:
      'Sube un archivo CSV, indica a qué campo va cada columna y revisa el resultado antes de crear ' +
      'nada.',
    sectionAria: 'Importar incidencias desde CSV',
    archivedTitle: 'El proyecto está archivado',
    archivedText: 'Restáuralo desde «Zona de peligro» para volver a importar.',
    forbiddenTitle: 'No puedes importar incidencias',
    forbiddenText: 'Solo quienes lideran el proyecto pueden importar incidencias.',
    stepsAria: 'Pasos de la importación',
    steps: {
      file: 'Archivo',
      columns: 'Columnas',
      review: 'Revisión',
      import: 'Importación',
    },
    sourceQuestion: '¿De dónde viene el archivo?',
    dropAria: (kind: string) => `Zona para soltar un archivo ${kind}`,
    rulesExport: (kind: string, tool: string) =>
      `Archivo ${kind} tal como lo exporta ${tool}, sin cambios.`,
    sourceNote:
      'Los comentarios y los enlaces a adjuntos llegan dentro de la descripción; los archivos ' +
      'adjuntos no se descargan.',
    warningsTitle: (count: number) => `Avisos sobre el archivo (${count})`,
    reading: 'Leyendo el archivo…',
    dropTitle: (kind: string) => `Suelta aquí tu archivo ${kind}`,
    dropText: 'o elige uno de tu equipo',
    pick: 'Elegir archivo',
    rulesFormat:
      'Formato CSV con codificación UTF-8 y una primera fila con los títulos de las columnas.',
    rulesMaxSize: (size: string) => `Tamaño máximo: ${size}. Hasta 20 000 filas.`,
    rulesSummary: 'El resumen es obligatorio; los demás campos son opcionales.',
    rows: 'filas',
    chooseOther: 'Elegir otro archivo',
    reviewBefore: 'Revisar antes de importar',
    reviewing: 'Revisando las filas',
    reviewHeading: 'Resultado de la revisión',
    rowsRead: 'Filas leídas',
    wouldCreate: 'Se crearían',
    withErrors: 'Con errores',
    errorsNote:
      'Las filas con errores no se importarán; el resto sí. Corrige el archivo y vuelve a subirlo si ' +
      'quieres incluirlas.',
    errorsCaption: 'Filas con errores',
    colRow: 'Fila',
    colFailure: 'Qué falla',
    firstErrors: (shown: number) =>
      `Se muestran las primeras ${shown}; el informe completo está en el archivo de errores.`,
    errorReport: 'Descargar informe de errores (CSV)',
    backToColumns: 'Volver a las columnas',
    importCount: (count: number) => `Importar ${count} incidencias`,
    progress: (status: string, processed: number, total: number) =>
      `${status}: ${processed} de ${total} filas`,
    finished: 'Importación terminada',
    createdIssues: 'Incidencias creadas',
    errorRows: 'Filas con errores',
    failedNote: 'La importación terminó con errores y no se pudo completar.',
    startOver: 'Empezar de nuevo',
    keepOpen: 'Puedes seguir en esta página mientras termina; no cierres la pestaña.',
    importAnother: 'Importar otro archivo',
    viewImported: 'Ver las incidencias importadas',
  },
  {
    sectionTitle: 'Import issues',
    sectionDescription:
      'Upload a CSV file, say which field each column goes to and review the result before ' +
      'creating anything.',
    sectionAria: 'Import issues from CSV',
    archivedTitle: 'The project is archived',
    archivedText: 'Restore it from "Danger zone" to import again.',
    forbiddenTitle: "You can't import issues",
    forbiddenText: 'Only project leads can import issues.',
    stepsAria: 'Import steps',
    steps: {
      file: 'File',
      columns: 'Columns',
      review: 'Review',
      import: 'Import',
    },
    sourceQuestion: 'Where does the file come from?',
    dropAria: (kind: string) => `Area to drop a ${kind} file`,
    rulesExport: (kind: string, tool: string) => `${kind} file as ${tool} exports it, unchanged.`,
    sourceNote:
      'Comments and attachment links arrive inside the description; attached files are not ' +
      'downloaded.',
    warningsTitle: (count: number) => `Warnings about the file (${count})`,
    reading: 'Reading the file…',
    dropTitle: (kind: string) => `Drop your ${kind} file here`,
    dropText: 'or choose one from your computer',
    pick: 'Choose file',
    rulesFormat: 'CSV format with UTF-8 encoding and a first row with the column titles.',
    rulesMaxSize: (size: string) => `Maximum size: ${size}. Up to 20,000 rows.`,
    rulesSummary: 'The summary is required; the other fields are optional.',
    rows: 'rows',
    chooseOther: 'Choose another file',
    reviewBefore: 'Review before importing',
    reviewing: 'Checking the rows',
    reviewHeading: 'Review result',
    rowsRead: 'Rows read',
    wouldCreate: 'Would be created',
    withErrors: 'With errors',
    errorsNote:
      'Rows with errors will not be imported; the rest will. Fix the file and upload it again if ' +
      'you want to include them.',
    errorsCaption: 'Rows with errors',
    colRow: 'Row',
    colFailure: 'What fails',
    firstErrors: (shown: number) =>
      `The first ${shown} are shown; the full report is in the error file.`,
    errorReport: 'Download the error report (CSV)',
    backToColumns: 'Back to columns',
    importCount: (count: number) => `Import ${count} issues`,
    progress: (status: string, processed: number, total: number) =>
      `${status}: ${processed} of ${total} rows`,
    finished: 'Import finished',
    createdIssues: 'Issues created',
    errorRows: 'Rows with errors',
    failedNote: 'The import ended with errors and could not be completed.',
    startOver: 'Start over',
    keepOpen: 'You can stay on this page while it finishes; do not close the tab.',
    importAnother: 'Import another file',
    viewImported: 'View the imported issues',
  },
);
