import { defineMessages } from '@corelog/core';

export const NOTE_COMPOSER_MESSAGES = defineMessages(
  {
    region: 'Nueva nota',
    collapsed: 'Escribe una nota…',
    titleSrLabel: 'Título de la nota (opcional)',
    titlePlaceholder: 'Título (opcional)',
    bodyLabel: 'Texto de la nota',
    bodyPlaceholder: 'Escribe tu nota. Puedes usar Markdown.',
    emptyError: 'Escribe un título o el texto de la nota.',
    bodyTooLong: (max: number) => `El texto admite hasta ${max} caracteres.`,
    color: 'Color',
    colorGroup: 'Color de la nota',
    privacy: 'Solo tú puedes ver tus notas',
    cancel: 'Cancelar',
    save: 'Guardar nota',
  },
  {
    region: 'New note',
    collapsed: 'Write a note…',
    titleSrLabel: 'Title of the note (optional)',
    titlePlaceholder: 'Title (optional)',
    bodyLabel: 'Note text',
    bodyPlaceholder: 'Write your note. You can use Markdown.',
    emptyError: 'Write a title or the text of the note.',
    bodyTooLong: (max: number) => `The text allows up to ${max} characters.`,
    color: 'Color',
    colorGroup: 'Note color',
    privacy: 'Only you can see your notes',
    cancel: 'Cancel',
    save: 'Save note',
  },
);
