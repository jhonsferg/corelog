import { defineMessages } from '@corelog/core';

export const INLINE_EDIT_MESSAGES = defineMessages(
  {
    saveError: 'No se pudo guardar. Revisa tu conexión e inténtalo de nuevo.',
    placeholder: 'Sin valor',
    hint: 'Enter para guardar, Esc para cancelar',
    saving: 'Guardando',
    editLabel: (label: string, value: string) => 'Editar ' + label + ': ' + value,
  },
  {
    saveError: 'Could not save. Check your connection and try again.',
    placeholder: 'No value',
    hint: 'Enter to save, Esc to cancel',
    saving: 'Saving',
    editLabel: (label: string, value: string) => 'Edit ' + label + ': ' + value,
  },
);
