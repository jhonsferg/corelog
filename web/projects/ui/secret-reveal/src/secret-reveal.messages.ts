import { defineMessages } from '@corelog/core';

export const SECRET_REVEAL_MESSAGES = defineMessages(
  {
    label: 'Secreto',
    created: (label: string) => label + ' creado.',
    warning: 'No volverás a ver este valor. Guárdalo ahora en un lugar seguro.',
    confirm: 'Ya lo copié',
    copy: 'Copiar',
    copied: 'Copiado',
    close: 'Cerrar',
  },
  {
    label: 'Secret',
    created: (label: string) => label + ' created.',
    warning: "You won't see this value again. Save it now somewhere safe.",
    confirm: "I've copied it",
    copy: 'Copy',
    copied: 'Copied',
    close: 'Close',
  },
);
