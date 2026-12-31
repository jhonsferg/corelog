import { defineMessages } from '@corelog/core';

export const INVITE_ROWS_MESSAGES = defineMessages(
  {
    invalidEmail: 'Introduce un correo electrónico válido',
    duplicateEmail: 'Este correo ya está en la lista',
  },
  {
    invalidEmail: 'Enter a valid email address',
    duplicateEmail: 'This email address is already in the list',
  },
);

export type InviteRowsTexts = (typeof INVITE_ROWS_MESSAGES)['es'];
