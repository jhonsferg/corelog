import { defineMessages } from '@corelog/core';

export const CHART_CARD_MESSAGES = defineMessages(
  {
    empty: 'Sin datos para mostrar',
    viewData: 'Ver datos',
    dataLabel: (title: string) => 'Datos: ' + title,
  },
  {
    empty: 'No data to show',
    viewData: 'View data',
    dataLabel: (title: string) => 'Data: ' + title,
  },
);
