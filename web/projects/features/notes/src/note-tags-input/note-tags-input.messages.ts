import { defineMessages } from '@corelog/core';

export const NOTE_TAGS_INPUT_MESSAGES = defineMessages(
  {
    label: 'Etiquetas',
    removeLabel: (tag: string) => `Quitar la etiqueta ${tag}`,
    remove: (tag: string) => `Quitar ${tag}`,
    full: 'Máximo de etiquetas alcanzado',
    placeholder: 'Añade una etiqueta y pulsa Enter',
    hint: (maxTags: number, maxLength: number) =>
      `Hasta ${maxTags} etiquetas, de ${maxLength} caracteres.`,
    existing: 'Etiquetas existentes',
  },
  {
    label: 'Tags',
    removeLabel: (tag: string) => `Remove the tag ${tag}`,
    remove: (tag: string) => `Remove ${tag}`,
    full: 'Maximum number of tags reached',
    placeholder: 'Add a tag and press Enter',
    hint: (maxTags: number, maxLength: number) =>
      `Up to ${maxTags} tags, ${maxLength} characters each.`,
    existing: 'Existing tags',
  },
);
