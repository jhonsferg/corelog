import { defineMessages } from '@corelog/core';

export const ORG_FORM_STEP_MESSAGES = defineMessages(
  {
    slugRule:
      'Usa 3 a 40 caracteres: minúsculas, números y guiones, sin guion al principio ni al final.',
    nameRequired: 'El nombre es obligatorio',
    nameMax: 'Usa como máximo 120 caracteres',
    formAria: 'Datos de la organización',
    nameLabel: 'Nombre de la organización',
    nameAria: 'Nombre de la organización',
    slugLabel: 'Identificador (slug)',
    slugAria: 'Identificador de la organización',
    preview: 'Tu organización se identificará como',
    slugTaken: 'Ese identificador ya está en uso. Elige otro.',
    slugReserved: 'Ese identificador está reservado. Elige otro.',
    back: 'Atrás',
    create: 'Crear organización',
  },
  {
    slugRule:
      'Use 3 to 40 characters: lowercase letters, numbers and hyphens, with no hyphen at the start or end.',
    nameRequired: 'The name is required',
    nameMax: 'Use at most 120 characters',
    formAria: 'Organization details',
    nameLabel: 'Organization name',
    nameAria: 'Organization name',
    slugLabel: 'Identifier (slug)',
    slugAria: 'Organization identifier',
    preview: 'Your organization will be identified as',
    slugTaken: 'That identifier is already in use. Choose another one.',
    slugReserved: 'That identifier is reserved. Choose another one.',
    back: 'Back',
    create: 'Create organization',
  },
);
