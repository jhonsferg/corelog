import { defineMessages } from '@corelog/core';

export const CATALOG_TABLE_MESSAGES = defineMessages(
  {
    emptyHint: 'Crea el primero para empezar.',
    defaultTag: 'Predeterminado',
    moveUp: 'Subir',
    moveDown: 'Bajar',
    useDefault: 'Usar como predeterminado',
    edit: 'Editar',
    remove: 'Eliminar',
    moveUpOf: (name: string) => `Subir ${name}`,
    moveDownOf: (name: string) => `Bajar ${name}`,
    useDefaultOf: (name: string) => `Usar ${name} como predeterminado`,
    editOf: (name: string) => `Editar ${name}`,
    removeOf: (name: string) => `Eliminar ${name}`,
  },
  {
    emptyHint: 'Create the first one to get started.',
    defaultTag: 'Default',
    moveUp: 'Up',
    moveDown: 'Down',
    useDefault: 'Use as default',
    edit: 'Edit',
    remove: 'Delete',
    moveUpOf: (name: string) => `Move ${name} up`,
    moveDownOf: (name: string) => `Move ${name} down`,
    useDefaultOf: (name: string) => `Use ${name} as default`,
    editOf: (name: string) => `Edit ${name}`,
    removeOf: (name: string) => `Delete ${name}`,
  },
);
