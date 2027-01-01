import { defineMessages } from '@corelog/core';

export const BULK_BAR_MESSAGES = defineMessages(
  {
    region: 'Acciones masivas',
    selected: (count: number) => (count === 1 ? '1 seleccionado' : `${count} seleccionados`),
    clear: 'Limpiar selección',
  },
  {
    region: 'Bulk actions',
    selected: (count: number) => (count === 1 ? '1 selected' : `${count} selected`),
    clear: 'Clear selection',
  },
);
