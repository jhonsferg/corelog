import { defineMessages } from '@corelog/core';

export const GADGET_CONFIG_DIALOG_MESSAGES = defineMessages(
  {
    fallbackLabel: 'gadget',
    headingAdd: (label: string) => `Añadir: ${label}`,
    headingEdit: (label: string) => `Configurar: ${label}`,
    titleLabel: 'Título',
    select: 'Seleccionar',
    titleMax: (max: number) => `Máximo ${max} caracteres.`,
    numberInvalid: 'Indica un número válido.',
    queryRequired: 'Elige un filtro guardado o escribe una consulta.',
    axesDistinct: 'Las filas y las columnas deben ser campos distintos.',
    cancel: 'Cancelar',
    addToDashboard: 'Añadir al panel',
    apply: 'Aplicar',
  },
  {
    fallbackLabel: 'gadget',
    headingAdd: (label: string) => `Add: ${label}`,
    headingEdit: (label: string) => `Configure: ${label}`,
    titleLabel: 'Title',
    select: 'Select',
    titleMax: (max: number) => `Maximum ${max} characters.`,
    numberInvalid: 'Enter a valid number.',
    queryRequired: 'Choose a saved filter or write a query.',
    axesDistinct: 'Rows and columns must be different fields.',
    cancel: 'Cancel',
    addToDashboard: 'Add to dashboard',
    apply: 'Apply',
  },
);
