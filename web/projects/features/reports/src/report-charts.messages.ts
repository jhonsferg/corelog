import { defineMessages } from '@corelog/core';

/** Axis titles and sentences of the chart of a report, read by screen readers too. */
export const REPORT_CHART_MESSAGES = defineMessages(
  {
    yRemaining: 'Trabajo restante',
    yAccumulated: 'Trabajo acumulado',
    points: 'Puntos',
    issues: 'Incidencias',
    days: 'Días',
    hours: 'Horas',
    issuesAndHours: 'Incidencias y horas',
    quantity: 'Cantidad',
    valueCount: (count: number) => `${count} ${count === 1 ? 'valor' : 'valores'}`,
    seriesSummary: (name: string, values: string, min: string, max: string, last: string) =>
      `${name}: ${values}, de ${min} a ${max}, último ${last}`,
    reportSummary: (title: string, parts: string) =>
      `${title}. ${parts}. Los datos completos están en la tabla siguiente.`,
    emptyReport: (title: string) => `${title}. Sin datos.`,
  },
  {
    yRemaining: 'Remaining work',
    yAccumulated: 'Accumulated work',
    points: 'Points',
    issues: 'Issues',
    days: 'Days',
    hours: 'Hours',
    issuesAndHours: 'Issues and hours',
    quantity: 'Quantity',
    valueCount: (count: number) => `${count} ${count === 1 ? 'value' : 'values'}`,
    seriesSummary: (name: string, values: string, min: string, max: string, last: string) =>
      `${name}: ${values}, from ${min} to ${max}, last ${last}`,
    reportSummary: (title: string, parts: string) =>
      `${title}. ${parts}. The full data is in the table below.`,
    emptyReport: (title: string) => `${title}. No data.`,
  },
);
