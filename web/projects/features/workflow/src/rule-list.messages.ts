import { defineMessages } from '@corelog/core';

export const RULE_LIST_MESSAGES = defineMessages(
  {
    none: 'Ninguna.',
    resolutionDefault: 'Hecho (resolución predeterminada)',
    typeOf: (title: string, position: number) => `Tipo de ${title.toLowerCase()} ${position}`,
    remove: 'Quitar',
    removeNamed: (label: string) => `Quitar ${label}`,
    addPlaceholder: 'Añadir…',
    addOf: (title: string) => `Añadir ${title.toLowerCase()}`,
  },
  {
    none: 'None.',
    resolutionDefault: 'Done (default resolution)',
    typeOf: (title: string, position: number) => `Type of ${title.toLowerCase()} ${position}`,
    remove: 'Remove',
    removeNamed: (label: string) => `Remove ${label}`,
    addPlaceholder: 'Add…',
    addOf: (title: string) => `Add ${title.toLowerCase()}`,
  },
);
