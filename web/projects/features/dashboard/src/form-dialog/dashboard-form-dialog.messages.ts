import { defineMessages } from '@corelog/core';

export const DASHBOARD_FORM_DIALOG_MESSAGES = defineMessages(
  {
    createHeading: 'Crear un panel',
    editHeading: 'Editar el panel',
    name: 'Nombre',
    nameRequired: 'Escribe un nombre para el panel.',
    nameMax: (max: number) => `Máximo ${max} caracteres.`,
    description: 'Descripción',
    columns: 'Columnas',
    layoutOne: 'Una columna',
    layoutTwoEqual: 'Dos columnas iguales',
    layoutThree: 'Tres columnas',
    layoutFirstWider: 'Dos columnas, la primera más ancha',
    layoutSecondWider: 'Dos columnas, la segunda más ancha',
    cancel: 'Cancelar',
    create: 'Crear panel',
    save: 'Guardar',
  },
  {
    createHeading: 'Create a dashboard',
    editHeading: 'Edit the dashboard',
    name: 'Name',
    nameRequired: 'Write a name for the dashboard.',
    nameMax: (max: number) => `Maximum ${max} characters.`,
    description: 'Description',
    columns: 'Columns',
    layoutOne: 'One column',
    layoutTwoEqual: 'Two equal columns',
    layoutThree: 'Three columns',
    layoutFirstWider: 'Two columns, the first wider',
    layoutSecondWider: 'Two columns, the second wider',
    cancel: 'Cancel',
    create: 'Create dashboard',
    save: 'Save',
  },
);

/** The texts of the dashboard form dialog in the current language. */
export type DashboardFormDialogTexts = typeof DASHBOARD_FORM_DIALOG_MESSAGES.es;
