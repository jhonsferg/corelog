import { defineMessages } from '@corelog/core';

/** Texts the chat helpers build: conversation kinds and the day separators. */
export const CHAT_FORMAT_MESSAGES = defineMessages(
  {
    kinds: { dm: 'Mensaje directo', group: 'Grupo', channel: 'Canal' },
    today: 'Hoy',
    yesterday: 'Ayer',
  },
  {
    kinds: { dm: 'Direct message', group: 'Group', channel: 'Channel' },
    today: 'Today',
    yesterday: 'Yesterday',
  },
);
