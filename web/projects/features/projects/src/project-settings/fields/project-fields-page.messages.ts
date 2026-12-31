import { defineMessages } from '@corelog/core';

/** Texts of the project fields page: the layout of the create form for each issue type. */
export const PROJECT_FIELDS_MESSAGES = defineMessages(
  {
    title: 'Campos',
    description:
      'Elige qué campos pide la creación de incidencias de cada tipo, en qué orden y cuáles son obligatorios.',
    ariaLabel: 'Campos de las incidencias del proyecto',
    loadFailed: 'No se pudieron cargar los campos.',
    typeLabel: 'Tipo de incidencia',
    systemFields: {
      summary: 'Resumen',
      description: 'Descripción',
      priority: 'Prioridad',
      assignee: 'Responsable',
      parent: 'Incidencia padre',
      due_date: 'Fecha límite',
      story_points: 'Puntos de historia',
      labels: 'Etiquetas',
    },
    customField: 'Campo personalizado',
    customFieldOption: (name: string) => `${name} (campo personalizado)`,
    required: 'Obligatorio',
    raise: (name: string) => `Subir ${name}`,
    lower: (name: string) => `Bajar ${name}`,
    removeField: (name: string) => `Quitar ${name}`,
    addField: 'Añadir un campo',
    save: 'Guardar campos',
    saved: 'Campos guardados',
  },
  {
    title: 'Fields',
    description:
      'Choose which fields the creation of issues of each type asks for, in which order and which are required.',
    ariaLabel: 'Fields of the issues of the project',
    loadFailed: 'The fields could not be loaded.',
    typeLabel: 'Issue type',
    systemFields: {
      summary: 'Summary',
      description: 'Description',
      priority: 'Priority',
      assignee: 'Assignee',
      parent: 'Parent issue',
      due_date: 'Due date',
      story_points: 'Story points',
      labels: 'Labels',
    },
    customField: 'Custom field',
    customFieldOption: (name: string) => `${name} (custom field)`,
    required: 'Required',
    raise: (name: string) => `Move ${name} up`,
    lower: (name: string) => `Move ${name} down`,
    removeField: (name: string) => `Remove ${name}`,
    addField: 'Add a field',
    save: 'Save fields',
    saved: 'Fields saved',
  },
);
