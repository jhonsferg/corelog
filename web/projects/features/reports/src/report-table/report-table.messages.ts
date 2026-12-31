import { defineMessages } from '@corelog/core';

export const REPORT_TABLE_MESSAGES = defineMessages(
  {
    caption: (title: string) => `Datos de ${title}`,
    showMore: (rows: number) => `Mostrar más (${rows} filas restantes)`,
  },
  {
    caption: (title: string) => `Data of ${title}`,
    showMore: (rows: number) => `Show more (${rows} rows left)`,
  },
);
