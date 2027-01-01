import { defineMessages } from '@corelog/core';

export const APPEARANCE_SECTION_MESSAGES = defineMessages(
  {
    themeTitle: 'Tema',
    themeDescription: 'El tema se guarda en este navegador y se aplica al abrir la aplicación.',
    themeGroup: 'Tema de la aplicación',
    themes: {
      light: { label: 'Claro', hint: 'Fondo claro, el más habitual' },
      dark: { label: 'Oscuro', hint: 'Fondo oscuro, más cómodo con poca luz' },
      system: { label: 'Sistema', hint: 'Sigue el tema de tu dispositivo' },
    },
    densityTitle: 'Densidad',
    densityDescription: 'Controla el espacio de las filas en tablas y listas.',
    densityGroup: 'Densidad de las tablas',
    densities: {
      comfortable: { label: 'Cómoda', hint: 'Filas con más aire entre sí' },
      compact: { label: 'Compacta', hint: 'Más filas visibles en las tablas' },
    },
  },
  {
    themeTitle: 'Theme',
    themeDescription: 'The theme is saved in this browser and applied when the app opens.',
    themeGroup: 'Application theme',
    themes: {
      light: { label: 'Light', hint: 'Light background, the most common' },
      dark: { label: 'Dark', hint: 'Dark background, easier in low light' },
      system: { label: 'System', hint: 'Follows the theme of your device' },
    },
    densityTitle: 'Density',
    densityDescription: 'Controls the row spacing in tables and lists.',
    densityGroup: 'Table density',
    densities: {
      comfortable: { label: 'Comfortable', hint: 'Rows with more space between them' },
      compact: { label: 'Compact', hint: 'More rows visible in tables' },
    },
  },
);
