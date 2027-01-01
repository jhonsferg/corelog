import { defineMessages } from '@corelog/core';

export const STEPPER_MESSAGES = defineMessages(
  {
    label: 'Progreso',
    stepOf: (current: number, total: number) => 'Paso ' + current + ' de ' + total,
    doneBack: (step: number) => 'Paso ' + step + ' completado: volver a ',
  },
  {
    label: 'Progress',
    stepOf: (current: number, total: number) => 'Step ' + current + ' of ' + total,
    doneBack: (step: number) => 'Step ' + step + ' completed: go back to ',
  },
);
