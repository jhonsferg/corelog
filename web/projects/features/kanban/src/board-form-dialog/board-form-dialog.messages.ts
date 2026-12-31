import { type KanbanBackground, type Language, defineMessages } from '@corelog/core';

/** The board colours, by value. Labels in the board and card screens come from here too. */
export const COLOUR_MESSAGES = defineMessages(
  {
    blue: 'Azul',
    sky: 'Celeste',
    green: 'Verde',
    lime: 'Lima',
    yellow: 'Amarillo',
    orange: 'Naranja',
    red: 'Rojo',
    pink: 'Rosa',
    purple: 'Morado',
    black: 'Negro',
  },
  {
    blue: 'Blue',
    sky: 'Sky blue',
    green: 'Green',
    lime: 'Lime',
    yellow: 'Yellow',
    orange: 'Orange',
    red: 'Red',
    pink: 'Pink',
    purple: 'Purple',
    black: 'Black',
  },
);

const BACKGROUND_VALUES: readonly KanbanBackground[] = [
  'blue',
  'sky',
  'green',
  'lime',
  'yellow',
  'orange',
  'red',
  'pink',
  'purple',
  'black',
];

/** The name of a colour in the given language; an unknown value shows as it is. */
export function colourName(value: string, language: Language = 'es'): string {
  const names: Readonly<Record<string, string>> = COLOUR_MESSAGES[language];
  return names[value] ?? value;
}

/** The colours a board or a label can take, in the given language. */
export function backgroundOptions(
  language: Language,
): readonly { value: KanbanBackground; label: string }[] {
  return BACKGROUND_VALUES.map((value) => ({ value, label: colourName(value, language) }));
}

/** Texts of the board settings and creation dialog. */
export const BOARD_FORM_MESSAGES = defineMessages(
  {
    settingsHeading: 'Ajustes del tablero',
    newHeading: 'Nuevo tablero',
    name: 'Nombre',
    nameRequired: 'El nombre es obligatorio.',
    description: 'Descripción',
    template: 'Plantilla',
    noTemplate: 'Sin plantilla',
    visibility: 'Quién puede verlo',
    visibilityOrg: 'Toda la organización puede verlo',
    visibilityPrivate: 'Solo los miembros del tablero',
    colour: 'Color',
    restore: 'Recuperar',
    archive: 'Archivar',
    delete: 'Eliminar',
    cancel: 'Cancelar',
    save: 'Guardar',
    create: 'Crear tablero',
  },
  {
    settingsHeading: 'Board settings',
    newHeading: 'New board',
    name: 'Name',
    nameRequired: 'The name is required.',
    description: 'Description',
    template: 'Template',
    noTemplate: 'No template',
    visibility: 'Who can see it',
    visibilityOrg: 'The whole organization can see it',
    visibilityPrivate: 'Only the board members',
    colour: 'Colour',
    restore: 'Restore',
    archive: 'Archive',
    delete: 'Delete',
    cancel: 'Cancel',
    save: 'Save',
    create: 'Create board',
  },
);
