import { defineMessages } from '@corelog/core';

export const CATALOG_DELETE_DIALOG_MESSAGES = defineMessages(
  {
    heading: (oneBare: string) => `Eliminar ${oneBare}`,
    inUseAfter: (usage: string) =>
      ` está en uso: ${usage} lo usan. Elige a qué elemento se moverán antes de eliminarlo.`,
    moveTo: 'Mover las incidencias a',
    pickItem: 'Elige un elemento',
    deleteBefore: 'Vas a eliminar',
    deleteAfter: '. Ninguna incidencia lo usa, así que no se moverá nada.',
    cancel: 'Cancelar',
    remove: 'Eliminar',
  },
  {
    heading: (oneBare: string) => `Delete ${oneBare}`,
    inUseAfter: (usage: string) =>
      ` is in use: ${usage} use it. Choose the item they will be moved to before deleting it.`,
    moveTo: 'Move the issues to',
    pickItem: 'Choose an item',
    deleteBefore: 'You are about to delete',
    deleteAfter: '. No issue uses it, so nothing will be moved.',
    cancel: 'Cancel',
    remove: 'Delete',
  },
);
