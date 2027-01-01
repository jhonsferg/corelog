import { defineMessages } from '@corelog/core';

export const COREQL_INPUT_MESSAGES = defineMessages(
  {
    placeholder: 'Escribe una consulta, por ejemplo: project = KAN AND statusCategory = todo',
    ariaLabel: 'Consulta avanzada',
    suggestions: 'Sugerencias',
    position: 'posición',
    useFix: (fix: string) => 'Usar «' + fix + '»',
    kinds: {
      field: 'Campo',
      operator: 'Operador',
      keyword: 'Palabra clave',
      function: 'Función',
      value: 'Valor',
    },
  },
  {
    placeholder: 'Type a query, for example: project = KAN AND statusCategory = todo',
    ariaLabel: 'Advanced query',
    suggestions: 'Suggestions',
    position: 'position',
    useFix: (fix: string) => 'Use «' + fix + '»',
    kinds: {
      field: 'Field',
      operator: 'Operator',
      keyword: 'Keyword',
      function: 'Function',
      value: 'Value',
    },
  },
);
