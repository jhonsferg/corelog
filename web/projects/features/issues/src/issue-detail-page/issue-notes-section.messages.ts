import { defineMessages } from '@corelog/core';

export const ISSUE_NOTES_MESSAGES = defineMessages(
  {
    section: 'Mis apuntes',
    sectionDescription: 'Solo tú puedes ver tus notas.',
    draftLabel: 'Nuevo apunte sobre esta incidencia',
    draftPlaceholder: 'Escribe un apunte privado…',
    add: 'Añadir a mis apuntes',
    empty: 'Aún no tienes apuntes sobre esta incidencia.',
    added: 'Apunte añadido a Mis apuntes',
    openNote: (headline: string) => `Abrir la nota ${headline}`,
  },
  {
    section: 'My notes',
    sectionDescription: 'Only you can see your notes.',
    draftLabel: 'New note about this issue',
    draftPlaceholder: 'Write a private note…',
    add: 'Add to my notes',
    empty: 'You have no notes about this issue yet.',
    added: 'Note added to My notes',
    openNote: (headline: string) => `Open the note ${headline}`,
  },
);
