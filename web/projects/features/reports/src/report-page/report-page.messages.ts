import { defineMessages } from '@corelog/core';

export const REPORT_PAGE_MESSAGES = defineMessages(
  {
    fallbackTitle: 'Reporte',
    allReports: 'Todos los reportes',
    exportCsv: 'Exportar CSV',
    showCumulative: 'Mostrar acumulado',
    summaryLabel: 'Resumen',
    noVersionsTitle: 'Este proyecto aún no tiene versiones',
    noVersionsDescription:
      'Crea una versión en la configuración del proyecto para ver su progreso.',
    emptyTitle: 'Sin datos en este periodo',
    emptyDescription: 'Prueba con otro rango de fechas, otro sprint o quita el filtro.',
    dataTitle: 'Datos',
    activeSuffix: ' (activo)',
    projectFallback: 'proyecto',
    generatedOn: (date: string) => `Generado el ${date}`,
    subjectGenerated: (subject: string, date: string) => `${subject} - generado el ${date}`,
  },
  {
    fallbackTitle: 'Report',
    allReports: 'All reports',
    exportCsv: 'Export CSV',
    showCumulative: 'Show cumulative',
    summaryLabel: 'Summary',
    noVersionsTitle: 'This project does not have any versions yet',
    noVersionsDescription: 'Create a version in the project settings to see its progress.',
    emptyTitle: 'No data in this period',
    emptyDescription: 'Try another date range, another sprint or remove the filter.',
    dataTitle: 'Data',
    activeSuffix: ' (active)',
    projectFallback: 'project',
    generatedOn: (date: string) => `Generated on ${date}`,
    subjectGenerated: (subject: string, date: string) => `${subject} - generated on ${date}`,
  },
);
