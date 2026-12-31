import { defineMessages } from '@corelog/core';

export const IMPORT_FLOW_MESSAGES = defineMessages(
  {
    notCsv: 'El archivo debe ser un CSV (extensión .csv).',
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
