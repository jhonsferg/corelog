import { defineMessages } from '@corelog/core';

export const GADGET_FRAME_MESSAGES = defineMessages(
  {
    errorMessage: 'No se pudo cargar este gadget.',
    refresh: 'Actualizar',
    refreshLabel: (title: string) => 'Actualizar ' + title,
    retry: 'Reintentar',
  },
  {
    errorMessage: 'This gadget could not be loaded.',
    refresh: 'Refresh',
    refreshLabel: (title: string) => 'Refresh ' + title,
    retry: 'Retry',
  },
);
