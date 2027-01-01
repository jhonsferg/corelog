import { defineMessages } from '@corelog/core';

export const FILTER_BAR_MESSAGES = defineMessages(
  {
    searchPlaceholder: 'Buscar',
    clear: 'Limpiar filtros',
    chipsLabel: 'Filtros activos',
    search: (text: string) => `Búsqueda: ${text}`,
    removeFilter: (text: string) => 'Quitar filtro ' + text,
  },
  {
    searchPlaceholder: 'Search',
    clear: 'Clear filters',
    chipsLabel: 'Active filters',
    search: (text: string) => `Search: ${text}`,
    removeFilter: (text: string) => 'Remove filter ' + text,
  },
);
