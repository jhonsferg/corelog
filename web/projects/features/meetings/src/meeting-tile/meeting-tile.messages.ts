import { defineMessages } from '@corelog/core';

/** Texts of one video square of the meeting grid. */
export const MEETING_TILE_MESSAGES = defineMessages(
  {
    screen: (name: string) => `Pantalla de ${name}`,
    you: (name: string) => `${name} (tú)`,
    noMicrophone: 'Sin micrófono',
  },
  {
    screen: (name: string) => `${name}'s screen`,
    you: (name: string) => `${name} (you)`,
    noMicrophone: 'No microphone',
  },
);
