import { defineMessages } from '@corelog/core';

export const DURATION_INPUT_MESSAGES = defineMessages(
  {
    placeholder: 'Ej.: 2h 30m',
    invalid: 'Usa semanas, días, horas y minutos, por ejemplo 1d 2h 30m.',
    mustBePositive: 'La duración debe ser mayor que cero.',
    tooLong: 'La duración es demasiado larga.',
  },
  {
    placeholder: 'E.g.: 2h 30m',
    invalid: 'Use weeks, days, hours and minutes, for example 1d 2h 30m.',
    mustBePositive: 'The duration must be greater than zero.',
    tooLong: 'The duration is too long.',
  },
);
