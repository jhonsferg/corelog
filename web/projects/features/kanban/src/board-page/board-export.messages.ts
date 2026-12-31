import { defineMessages } from '@corelog/core';

/** Column titles of a board exported to PDF or Excel, one row per card. */
export const BOARD_EXPORT_MESSAGES = defineMessages(
  { columns: ['Lista', 'Tarjeta', 'Vence', 'Etiquetas'] },
  { columns: ['List', 'Card', 'Due', 'Labels'] },
);
