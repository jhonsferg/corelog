import { defineMessages } from '@corelog/core';

/** Texts of the archived lists and cards dialog. */
export const ARCHIVED_MESSAGES = defineMessages(
  {
    heading: 'Archivados',
    list: (name: string) => `Lista: ${name}`,
    card: (title: string, list: string) => `${title} (${list})`,
    restore: 'Recuperar',
    empty: 'No hay nada archivado.',
  },
  {
    heading: 'Archived',
    list: (name: string) => `List: ${name}`,
    card: (title: string, list: string) => `${title} (${list})`,
    restore: 'Restore',
    empty: 'Nothing is archived.',
  },
);
