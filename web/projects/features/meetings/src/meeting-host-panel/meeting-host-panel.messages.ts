import { defineMessages } from '@corelog/core';

/** Texts of the moderation panel of a meeting. */
export const MEETING_HOST_MESSAGES = defineMessages(
  {
    title: 'Moderación',
    unlock: 'Desbloquear reunión',
    lock: 'Bloquear reunión',
    endForAll: 'Terminar para todos',
    waitingTitle: (count: number) => `En la sala de espera (${count})`,
    nobodyWaiting: 'Nadie espera para entrar.',
    since: (date: string) => `Desde ${date}`,
    admit: 'Admitir',
    deny: 'Rechazar',
    participantsTitle: (count: number) => `Participantes (${count})`,
    nobodyElse: 'Todavía no hay nadie más en la reunión.',
    remove: 'Quitar',
  },
  {
    title: 'Moderation',
    unlock: 'Unlock meeting',
    lock: 'Lock meeting',
    endForAll: 'End for everyone',
    waitingTitle: (count: number) => `In the waiting room (${count})`,
    nobodyWaiting: 'Nobody is waiting to join.',
    since: (date: string) => `Since ${date}`,
    admit: 'Admit',
    deny: 'Decline',
    participantsTitle: (count: number) => `Participants (${count})`,
    nobodyElse: 'There is nobody else in the meeting yet.',
    remove: 'Remove',
  },
);
