import { defineMessages } from '@corelog/core';

export const GADGET_MATRIX_MESSAGES = defineMessages(
  {
    noIssues: 'Sin incidencias para mostrar.',
    noIssuesDescription:
      'Cuando haya incidencias que coincidan, verás aquí el cruce de los dos campos.',
    caption: (rows: string, columns: string) => `Incidencias por ${rows} y ${columns}`,
  },
  {
    noIssues: 'No issues to show.',
    noIssuesDescription: 'When matching issues exist, the cross of the two fields will show here.',
    caption: (rows: string, columns: string) => `Issues by ${rows} and ${columns}`,
  },
);
