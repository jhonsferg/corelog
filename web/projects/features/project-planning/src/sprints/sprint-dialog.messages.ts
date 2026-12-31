import { defineMessages } from '@corelog/core';

export const SPRINT_DIALOG_MESSAGES = defineMessages(
  {
    headings: { create: 'Crear sprint', edit: 'Editar sprint', start: 'Iniciar sprint' },
    startSubtitle: 'Confirma el nombre, las fechas y el objetivo antes de empezar.',
    name: 'Nombre',
    nameRequired: 'Escribe un nombre.',
    nameTooLong: (max: number) => `Máximo ${max} caracteres.`,
    start: 'Inicio',
    end: 'Fin',
    dateOrder: 'El fin no puede ser anterior al inicio.',
    goal: 'Objetivo',
    noIssues: 'El sprint no tiene incidencias. Quiero iniciarlo así.',
    cancel: 'Cancelar',
  },
  {
    headings: { create: 'Create sprint', edit: 'Edit sprint', start: 'Start sprint' },
    startSubtitle: 'Confirm the name, the dates and the goal before starting.',
    name: 'Name',
    nameRequired: 'Write a name.',
    nameTooLong: (max: number) => `Maximum ${max} characters.`,
    start: 'Start',
    end: 'End',
    dateOrder: 'The end cannot be before the start.',
    goal: 'Goal',
    noIssues: 'The sprint has no issues. I want to start it anyway.',
    cancel: 'Cancel',
  },
);
