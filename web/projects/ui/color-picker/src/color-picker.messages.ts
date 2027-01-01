import { defineMessages } from '@corelog/core';

import { HEX_COLOR_ERROR, PALETTE_NAMES } from './color-value';

export const COLOR_PICKER_MESSAGES = defineMessages(
  {
    names: PALETTE_NAMES,
    customLabel: 'Color personalizado (hex)',
    hexError: HEX_COLOR_ERROR,
  },
  {
    names: [
      'Red',
      'Orange',
      'Yellow',
      'Lime green',
      'Mint',
      'Sky blue',
      'Blue',
      'Violet',
      'Lavender',
      'Pink',
      'Gray',
      'Slate gray',
    ],
    customLabel: 'Custom color (hex)',
    hexError: 'Use a 6-digit hexadecimal color, for example: #RRGGBB.',
  },
);
