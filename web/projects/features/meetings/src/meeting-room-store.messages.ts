import { defineMessages } from '@corelog/core';

/** Texts of the meeting screen state: the lobby answers and how a call ends. */
export const MEETING_STORE_MESSAGES = defineMessages(
  {
    lobby: {
      denied: 'Un anfitrión ha rechazado tu entrada.',
      expired: 'La solicitud de entrada ha caducado. Vuelve a intentar entrar.',
      cancelled: 'La solicitud de entrada se canceló.',
    },
    callClosed:
      'Se cerró la conexión con la reunión. Si la reunión terminó, ya no puedes volver a entrar.',
    endedByYou: 'Terminaste la reunión para todos.',
    left: 'Saliste de la reunión.',
  },
  {
    lobby: {
      denied: 'A host has declined your entry.',
      expired: 'The entry request has expired. Try to join again.',
      cancelled: 'The entry request was cancelled.',
    },
    callClosed:
      'The connection to the meeting was closed. If the meeting has ended, you can no longer join it.',
    endedByYou: 'You ended the meeting for everyone.',
    left: 'You left the meeting.',
  },
);
