import { defineMessages } from '@corelog/core';

/** Texts of the card history, collapsed until the user asks for it. */
export const CARD_HISTORY_MESSAGES = defineMessages(
  {
    title: 'Historial',
    show: 'Ver historial',
    hide: 'Ocultar historial',
    failed: 'No se pudo cargar el historial.',
    empty: 'Esta tarjeta todavía no tiene historial.',
    loading: 'Cargando historial…',
  },
  {
    title: 'History',
    show: 'Show history',
    hide: 'Hide history',
    failed: 'The history could not be loaded.',
    empty: 'This card has no history yet.',
    loading: 'Loading history…',
  },
);
