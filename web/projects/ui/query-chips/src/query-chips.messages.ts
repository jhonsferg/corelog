import { defineMessages } from '@corelog/core';

export const QUERY_CHIPS_MESSAGES = defineMessages(
  {
    chipsLabel: 'Filtros activos',
    removeFilter: (text: string) => 'Quitar filtro ' + text,
    clear: 'Limpiar filtros',
  },
  {
    chipsLabel: 'Active filters',
    removeFilter: (text: string) => 'Remove filter ' + text,
    clear: 'Clear filters',
  },
);
