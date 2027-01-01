import { defineMessages } from '@corelog/core';

export const AUTH_STEPPER_MESSAGES = defineMessages(
  {
    label: 'Progreso del registro',
    step: (current: number, total: number) => `Paso ${current} de ${total}`,
    completed: (step: number) => `Paso ${step} completado: volver a `,
    current: (step: number, total: number) => `Paso ${step} de ${total}: `,
  },
  {
    label: 'Registration progress',
    step: (current: number, total: number) => `Step ${current} of ${total}`,
    completed: (step: number) => `Step ${step} completed: go back to `,
    current: (step: number, total: number) => `Step ${step} of ${total}: `,
  },
);
