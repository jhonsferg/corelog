import { defineMessages } from '@corelog/core';

export const ISSUE_FORM_MESSAGES = defineMessages(
  {
    formLabel: 'Nueva incidencia',
    mainSection: 'Datos principales',
    summary: 'Resumen',
    summaryHelper: (min: number) =>
      `Describe el problema en una frase (mínimo ${min} caracteres).`,
    summaryRequired: 'Escribe un resumen.',
    summaryMinlength: 'El resumen es demasiado corto',
    summaryMaxlength: (max: number) => `El resumen no puede superar ${max} caracteres.`,
    description: 'Descripción',
    descriptionPlaceholder:
      'Describe el problema, los pasos para reproducirlo y el resultado esperado. Usa @ para mencionar.',
    descriptionRequired: 'Describe la incidencia.',
    descriptionMinlength: 'La descripción es demasiado corta',
    classification: 'Clasificación',
    project: 'Proyecto',
    chooseProject: 'Elige un proyecto',
    projectRequired: 'Elige un proyecto.',
    type: 'Tipo',
    priority: 'Prioridad',
    assignTo: 'Asignar a',
    unassigned: 'Sin asignar',
    cancel: 'Cancelar',
    create: 'Crear incidencia',
  },
  {
    formLabel: 'New issue',
    mainSection: 'Main details',
    summary: 'Summary',
    summaryHelper: (min: number) =>
      `Describe the problem in one sentence (at least ${min} characters).`,
    summaryRequired: 'Enter a summary.',
    summaryMinlength: 'The summary is too short',
    summaryMaxlength: (max: number) => `The summary cannot exceed ${max} characters.`,
    description: 'Description',
    descriptionPlaceholder:
      'Describe the problem, the steps to reproduce it and the expected result. Use @ to mention someone.',
    descriptionRequired: 'Describe the issue.',
    descriptionMinlength: 'The description is too short',
    classification: 'Classification',
    project: 'Project',
    chooseProject: 'Choose a project',
    projectRequired: 'Choose a project.',
    type: 'Type',
    priority: 'Priority',
    assignTo: 'Assign to',
    unassigned: 'Unassigned',
    cancel: 'Cancel',
    create: 'Create issue',
  },
);
