import { defineMessages } from '@corelog/core';

export const INVITE_EMAILS_INPUT_MESSAGES = defineMessages(
  {
    placeholder: 'ana@empresa.com',
    remove: (email: string) => `Quitar ${email}`,
  },
  {
    placeholder: 'ana@company.com',
    remove: (email: string) => `Remove ${email}`,
  },
);
