import { defineMessages } from '@corelog/core';

export const MAPPING_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Mover las incidencias de los estados que se quitan',
    text:
      'Hay incidencias en estados que ya no estarán en el flujo. Elige a qué estado pasa cada ' +
      'grupo.',
    choose: 'Elige un estado',
    oneIssue: '1 incidencia',
    issues: (count: number) => `${count} incidencias`,
    cancel: 'Cancelar',
    continue: 'Continuar',
  },
  {
    heading: 'Move the issues of the statuses being removed',
    text:
      'Some issues sit in statuses that will no longer be in the workflow. Choose the status ' +
      'each group moves to.',
    choose: 'Choose a status',
    oneIssue: '1 issue',
    issues: (count: number) => `${count} issues`,
    cancel: 'Cancel',
    continue: 'Continue',
  },
);
