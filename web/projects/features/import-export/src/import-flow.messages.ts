import { defineMessages } from '@corelog/core';

export const IMPORT_FLOW_MESSAGES = defineMessages(
  {
    notCsv: 'El archivo debe ser un CSV (extensión .csv).',
    notJson: 'El archivo debe ser un JSON (extensión .json).',
    genericCsv: 'CSV genérico',
    howTo: {
      csv: 'Cualquier herramienta que exporte CSV con los títulos en la primera fila.',
      jira: 'En Jira, en la búsqueda de incidencias, exporta a «CSV (todos los campos)».',
      trello:
        'En Trello, abre el menú del tablero, elige Imprimir y exportar, y luego «Exportar JSON».',
      linear: 'En Linear, exporta las incidencias a CSV desde la vista de incidencias.',
      asana: 'En Asana, abre el proyecto, elige Exportar/Imprimir y descarga el CSV.',
      clickup: 'En ClickUp, abre la lista, elige Exportar y después CSV.',
    },
    empty: 'El archivo está vacío.',
    tooLarge: (max: string) => `El archivo supera el máximo de ${max}.`,
    statuses: {
      queued: 'En cola',
      validating: 'Preparando',
      running: 'Importando',
      done: 'Terminada',
      failed: 'Con errores',
    },
  },
  {
    notCsv: 'The file must be a CSV (.csv extension).',
    notJson: 'The file must be a JSON (.json extension).',
    genericCsv: 'Generic CSV',
    howTo: {
      csv: 'Any tool that exports CSV with the titles in the first row.',
      jira: 'In Jira, in the issue search, export to "CSV (all fields)".',
      trello: 'In Trello, open the board menu, choose Print and export, then "Export as JSON".',
      linear: 'In Linear, export the issues to CSV from the issues view.',
      asana: 'In Asana, open the project, choose Export/Print and download the CSV.',
      clickup: 'In ClickUp, open the list, choose Export and then CSV.',
    },
    empty: 'The file is empty.',
    tooLarge: (max: string) => `The file is larger than the maximum of ${max}.`,
    statuses: {
      queued: 'Queued',
      validating: 'Preparing',
      running: 'Importing',
      done: 'Done',
      failed: 'With errors',
    },
  },
);
