import { defineMessages } from '@corelog/core';

export const BOARD_COLUMN_HEADER_MESSAGES = defineMessages(
  {
    wip: {
      ok: 'Dentro del límite',
      below_min: 'Por debajo del mínimo',
      at_max: 'Límite alcanzado',
      over_max: 'Límite superado',
    },
    minLimit: (value: number) => `mínimo ${value}`,
    maxLimit: (value: number) => `máximo ${value}`,
    noLimit: 'Sin límite de trabajo en curso',
  },
  {
    wip: {
      ok: 'Within the limit',
      below_min: 'Below the minimum',
      at_max: 'Limit reached',
      over_max: 'Limit exceeded',
    },
    minLimit: (value: number) => `minimum ${value}`,
    maxLimit: (value: number) => `maximum ${value}`,
    noLimit: 'No work-in-progress limit',
  },
);
