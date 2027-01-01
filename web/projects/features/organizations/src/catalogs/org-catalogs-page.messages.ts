import { defineMessages } from '@corelog/core';

export const ORG_CATALOGS_PAGE_MESSAGES = defineMessages(
  {
    title: 'Tipos, prioridades y resoluciones',
    subtitleOf: (name: string) => `Catálogos de ${name}`,
    readOnlyTitle: 'Solo lectura',
    readOnlyBody:
      'Puedes ver los catálogos de la organización. Solo los administradores pueden cambiarlos.',
    tablistAria: 'Catálogos de incidencias',
    orderUpdated: 'Orden actualizado',
    saveFallback: 'No se pudo guardar. Inténtalo de nuevo.',
    saved: (name: string) => `Se guardaron los cambios de ${name}`,
    created: (name: string) => `Se creó ${name}`,
    reorderFallback: 'No se pudo cambiar el orden.',
    defaultChanged: (name: string) => `${name} es ahora el predeterminado`,
    defaultFallback: 'No se pudo cambiar el predeterminado.',
    deleteFallback: 'No se pudo eliminar. Inténtalo de nuevo.',
    deleted: (name: string) => `Se eliminó ${name}`,
  },
  {
    title: 'Types, priorities and resolutions',
    subtitleOf: (name: string) => `Catalogs of ${name}`,
    readOnlyTitle: 'Read only',
    readOnlyBody:
      'You can view the catalogs of the organization. Only administrators can change them.',
    tablistAria: 'Issue catalogs',
    orderUpdated: 'Order updated',
    saveFallback: 'The changes could not be saved. Try again.',
    saved: (name: string) => `Changes to ${name} were saved`,
    created: (name: string) => `${name} was created`,
    reorderFallback: 'The order could not be changed.',
    defaultChanged: (name: string) => `${name} is now the default`,
    defaultFallback: 'The default could not be changed.',
    deleteFallback: 'The item could not be deleted. Try again.',
    deleted: (name: string) => `${name} was deleted`,
  },
);
