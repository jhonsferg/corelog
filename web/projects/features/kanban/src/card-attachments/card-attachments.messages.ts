import { defineMessages } from '@corelog/core';

/** Texts of the card attachments: the list, the upload and the delete action. */
export const CARD_ATTACHMENTS_MESSAGES = defineMessages(
  {
    heading: 'Adjuntos',
    empty: 'Sin adjuntos',
    remove: (name: string) => `Eliminar el archivo ${name}`,
    upload: 'Adjuntar archivo',
    tooLarge: 'El archivo supera el límite de 10 MB.',
  },
  {
    heading: 'Attachments',
    empty: 'No attachments',
    remove: (name: string) => `Delete the file ${name}`,
    upload: 'Attach a file',
    tooLarge: 'The file is larger than the 10 MB limit.',
  },
);
