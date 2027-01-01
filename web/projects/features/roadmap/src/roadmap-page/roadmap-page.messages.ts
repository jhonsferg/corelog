import { defineMessages } from '@corelog/core';

export const ROADMAP_PAGE_MESSAGES = defineMessages(
  {
    title: 'Hoja de ruta',
    subtitle: 'Planifica en el tiempo las épicas, versiones y sprints del proyecto.',
    print: 'Imprimir',
    groupBy: 'Agrupar por',
    filterByStatus: 'Filtrar por estado',
    searchPlaceholder: 'Buscar en la hoja de ruta',
    view: 'Vista',
    timeScale: 'Escala de tiempo',
    zooms: {
      week: 'Semanas',
      month: 'Meses',
      quarter: 'Trimestres',
    },
    filters: {
      all: 'Todas',
      open: 'Abiertas',
      done: 'Terminadas',
    },
    views: {
      timeline: 'Línea de tiempo',
      table: 'Vista de tabla',
    },
    noMatchTitle: 'Nada coincide con los filtros',
    noMatchDescription: 'Prueba con otra búsqueda o muestra todos los elementos.',
    emptyTitles: {
      version: 'Aún no hay versiones',
      sprint: 'Aún no hay sprints',
      epic: 'Aún no hay épicas',
    },
    emptyDescription:
      'Crea épicas con fechas, o versiones y sprints, y aparecerán aquí en el tiempo.',
    timelineLabel: 'Hoja de ruta del proyecto',
    noDated: 'Ningún elemento tiene fechas todavía.',
    cardsAria: 'Elementos de la hoja de ruta',
    progress: 'Progreso',
    progressOf: (title: string) => `Progreso de ${title}`,
    status: 'Estado',
    start: 'Inicio',
    end: 'Fin',
    undatedTitle: (count: number) => `Sin fechas (${count})`,
    undatedHint:
      'Añade fechas de inicio y fin a estos elementos para verlos en la línea de tiempo.',
    orderError: 'No se pudo guardar el orden. Se restauró el orden anterior.',
  },
  {
    title: 'Roadmap',
    subtitle: 'Plan the project epics, versions and sprints over time.',
    print: 'Print',
    groupBy: 'Group by',
    filterByStatus: 'Filter by status',
    searchPlaceholder: 'Search the roadmap',
    view: 'View',
    timeScale: 'Time scale',
    zooms: {
      week: 'Weeks',
      month: 'Months',
      quarter: 'Quarters',
    },
    filters: {
      all: 'All',
      open: 'Open',
      done: 'Done',
    },
    views: {
      timeline: 'Timeline',
      table: 'Table view',
    },
    noMatchTitle: 'Nothing matches the filters',
    noMatchDescription: 'Try another search or show all the items.',
    emptyTitles: {
      version: 'There are no versions yet',
      sprint: 'There are no sprints yet',
      epic: 'There are no epics yet',
    },
    emptyDescription:
      'Create epics with dates, or versions and sprints, and they will show here over time.',
    timelineLabel: 'Project roadmap',
    noDated: 'No item has dates yet.',
    cardsAria: 'Roadmap items',
    progress: 'Progress',
    progressOf: (title: string) => `Progress of ${title}`,
    status: 'Status',
    start: 'Start',
    end: 'End',
    undatedTitle: (count: number) => `No dates (${count})`,
    undatedHint: 'Add start and end dates to these items to see them on the timeline.',
    orderError: 'The order could not be saved. The previous order was restored.',
  },
);

/** The texts of the roadmap page in the current language. */
export type RoadmapPageTexts = typeof ROADMAP_PAGE_MESSAGES.es;
