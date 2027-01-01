import { defineMessages } from '@corelog/core';

export const FIELD_EDITOR_MESSAGES = defineMessages(
  {
    select: 'Seleccionar',
    labelsPlaceholder: 'etiqueta, otra etiqueta',
    labelsAria: (label: string) => label + ' (separadas por comas)',
  },
  {
    select: 'Select',
    labelsPlaceholder: 'label, another label',
    labelsAria: (label: string) => label + ' (separated by commas)',
  },
);
