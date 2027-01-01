import { defineMessages } from '@corelog/core';

export const INVITE_FORM_MESSAGES = defineMessages(
  {
    noEmail: 'Introduce al menos un correo electrónico',
    invalidEmail: 'Revisa los correos: alguno no tiene un formato válido',
    tooMany: (max: number) => `Puedes invitar a ${max} personas como máximo por envío`,
  },
  {
    noEmail: 'Enter at least one email address',
    invalidEmail: 'Check the emails: one of them is not in a valid format',
    tooMany: (max: number) => `You can invite up to ${max} people per submission`,
  },
);

export type InviteFormTexts = (typeof INVITE_FORM_MESSAGES)['es'];
