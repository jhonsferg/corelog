import { defineMessages } from '@corelog/core';

export const TEMPLATES_DIALOG_MESSAGES = defineMessages(
  {
    heading: 'Restaurar una plantilla',
    subtitle:
      'Reemplaza el flujo actual por el de una plantilla. Los cambios sin guardar se pierden.',
    loadFailed: 'No se pudieron cargar las plantillas.',
    retry: 'Reintentar',
    loading: 'Cargando plantillas…',
    legend: 'Plantillas disponibles',
    cancel: 'Cancelar',
    apply: 'Aplicar plantilla',
  },
  {
    heading: 'Restore a template',
    subtitle:
      'Replaces the current workflow with the one from a template. Unsaved changes are lost.',
    loadFailed: 'The templates could not be loaded.',
    retry: 'Retry',
    loading: 'Loading templates…',
    legend: 'Available templates',
    cancel: 'Cancel',
    apply: 'Apply template',
  },
);
