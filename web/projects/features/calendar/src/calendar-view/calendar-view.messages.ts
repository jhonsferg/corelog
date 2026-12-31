import { defineMessages } from '@corelog/core';

export const CALENDAR_VIEW_MESSAGES = defineMessages(
  {
    section: 'Calendario',
    previous: 'Anterior',
    next: 'Siguiente',
    today: 'Hoy',
    feed: 'Suscribirse (ICS)',
    newEvent: 'Nuevo evento',
    viewsLabel: 'Vista del calendario',
    views: { month: 'Mes', week: 'Semana', day: 'Día', agenda: 'Agenda' },
    legend: 'Qué mostrar',
    allProjects: 'Todos los proyectos',
    filterProjects: 'Filtrar por proyecto',
    truncated:
      'Hay demasiados elementos en este periodo y solo se muestran los primeros. ' +
      'Acota el periodo o filtra por proyecto.',
    loadFailed: 'No se pudo cargar el calendario. Inténtalo de nuevo.',
    emptyTitle: 'No hay nada en este periodo.',
    emptyHint: 'Crea un evento o cambia de mes.',
    deleteRecurringTitle: 'Eliminar evento repetido',
    deleteRecurringSubtitle: 'Elige qué quieres eliminar.',
    deleteRecurringCopy:
      'Este evento se repite. Puedes cancelar solo esta ocurrencia o eliminar toda la serie.',
    cancel: 'Cancelar',
    deleteOccurrence: 'Solo esta ocurrencia',
    deleteSeries: 'Toda la serie',
    deleteTitle: 'Eliminar evento',
    deleteDescription:
      'El evento se eliminará para todas las personas invitadas. ' +
      'Esta acción no se puede deshacer.',
    delete: 'Eliminar',
  },
  {
    section: 'Calendar',
    previous: 'Previous',
    next: 'Next',
    today: 'Today',
    feed: 'Subscribe (ICS)',
    newEvent: 'New event',
    viewsLabel: 'Calendar view',
    views: { month: 'Month', week: 'Week', day: 'Day', agenda: 'Agenda' },
    legend: 'What to show',
    allProjects: 'All projects',
    filterProjects: 'Filter by project',
    truncated:
      'There are too many items in this period and only the first ones are shown. ' +
      'Narrow the period or filter by project.',
    loadFailed: 'The calendar could not be loaded. Try again.',
    emptyTitle: 'Nothing in this period.',
    emptyHint: 'Create an event or change the month.',
    deleteRecurringTitle: 'Delete repeated event',
    deleteRecurringSubtitle: 'Choose what you want to delete.',
    deleteRecurringCopy:
      'This event repeats. You can cancel only this occurrence or delete the whole series.',
    cancel: 'Cancel',
    deleteOccurrence: 'Only this occurrence',
    deleteSeries: 'The whole series',
    deleteTitle: 'Delete event',
    deleteDescription:
      'The event will be deleted for all invited people. ' +
      'This action cannot be undone.',
    delete: 'Delete',
  },
);
