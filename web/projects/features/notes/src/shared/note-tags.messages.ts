import { defineMessages, NOTE_TAGS_MAX, NOTE_TAG_MAX } from '@corelog/core';

/** Messages of the tag rules of a note, shown when an entry is rejected. */
export const NOTE_TAG_MESSAGES = defineMessages(
  {
    tooLong: `Cada etiqueta puede tener hasta ${NOTE_TAG_MAX} caracteres.`,
    tooMany: `Una nota admite hasta ${NOTE_TAGS_MAX} etiquetas.`,
  },
  {
    tooLong: `Each tag can have up to ${NOTE_TAG_MAX} characters.`,
    tooMany: `A note accepts up to ${NOTE_TAGS_MAX} tags.`,
  },
);
