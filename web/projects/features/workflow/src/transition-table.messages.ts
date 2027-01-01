import { defineMessages } from '@corelog/core';

export const TRANSITION_TABLE_MESSAGES = defineMessages(
  {
    empty:
      'Este flujo todavía no tiene transiciones. Sin ellas nadie puede cambiar el estado de una ' +
      'incidencia.',
    tableAria: 'Tabla de transiciones',
    caption: 'Transiciones del flujo de trabajo',
    name: 'Nombre',
    from: 'Desde',
    to: 'Hasta',
    rules: 'Reglas',
    actions: 'Acciones',
    any: 'Cualquiera',
    noRules: 'Sin reglas',
    condition: 'condición',
    conditions: 'condiciones',
    validation: 'validación',
    validations: 'validaciones',
    postFunction: 'acción posterior',
    postFunctions: 'acciones posteriores',
    duplicate: 'Duplicar',
    duplicateNamed: (name: string) => `Duplicar ${name}`,
    remove: 'Eliminar',
    removeNamed: (name: string) => `Eliminar ${name}`,
    add: 'Añadir transición',
  },
  {
    empty:
      'This workflow has no transitions yet. Without them nobody can change the status of an ' +
      'issue.',
    tableAria: 'Transitions table',
    caption: 'Workflow transitions',
    name: 'Name',
    from: 'From',
    to: 'To',
    rules: 'Rules',
    actions: 'Actions',
    any: 'Any',
    noRules: 'No rules',
    condition: 'condition',
    conditions: 'conditions',
    validation: 'validator',
    validations: 'validators',
    postFunction: 'post-function',
    postFunctions: 'post-functions',
    duplicate: 'Duplicate',
    duplicateNamed: (name: string) => `Duplicate ${name}`,
    remove: 'Delete',
    removeNamed: (name: string) => `Delete ${name}`,
    add: 'Add transition',
  },
);
