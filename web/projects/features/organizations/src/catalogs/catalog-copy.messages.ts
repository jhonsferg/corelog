import { defineMessages } from '@corelog/core';

/** Wording of each catalog: tab label, titles, intro and button labels. */
export const CATALOG_COPY_MESSAGES = defineMessages(
  {
    'issue-types': {
      title: 'Tipos de incidencia',
      intro:
        'Los tipos clasifican el trabajo: tareas, errores, historias. La épica y la subtarea son obligatorias y no se pueden eliminar.',
      one: 'el tipo de incidencia',
      oneBare: 'tipo de incidencia',
      createLabel: 'Nuevo tipo',
      newTitle: 'Nuevo tipo de incidencia',
      editTitle: 'Editar tipo de incidencia',
      emptyTitle: 'Aún no hay tipos de incidencia',
    },
    priorities: {
      title: 'Prioridades',
      intro:
        'Las prioridades indican la urgencia. Arrastra las filas para ordenarlas de la más urgente a la menos urgente.',
      one: 'la prioridad',
      oneBare: 'prioridad',
      createLabel: 'Nueva prioridad',
      newTitle: 'Nueva prioridad',
      editTitle: 'Editar prioridad',
      emptyTitle: 'Aún no hay prioridades',
    },
    resolutions: {
      title: 'Resoluciones',
      intro:
        'La resolución explica cómo terminó una incidencia: hecha, descartada, duplicada. Se asigna al resolverla.',
      one: 'la resolución',
      oneBare: 'resolución',
      createLabel: 'Nueva resolución',
      newTitle: 'Nueva resolución',
      editTitle: 'Editar resolución',
      emptyTitle: 'Aún no hay resoluciones',
    },
  },
  {
    'issue-types': {
      title: 'Issue types',
      intro:
        'Types classify the work: tasks, bugs, stories. The epic and the subtask are required and cannot be deleted.',
      one: 'the issue type',
      oneBare: 'issue type',
      createLabel: 'New type',
      newTitle: 'New issue type',
      editTitle: 'Edit issue type',
      emptyTitle: 'There are no issue types yet',
    },
    priorities: {
      title: 'Priorities',
      intro:
        'Priorities show the urgency. Drag the rows to sort them from the most urgent to the least urgent.',
      one: 'the priority',
      oneBare: 'priority',
      createLabel: 'New priority',
      newTitle: 'New priority',
      editTitle: 'Edit priority',
      emptyTitle: 'There are no priorities yet',
    },
    resolutions: {
      title: 'Resolutions',
      intro:
        'The resolution explains how an issue ended: done, discarded, duplicate. It is set when the issue is resolved.',
      one: 'the resolution',
      oneBare: 'resolution',
      createLabel: 'New resolution',
      newTitle: 'New resolution',
      editTitle: 'Edit resolution',
      emptyTitle: 'There are no resolutions yet',
    },
  },
);

/** Texts shared by the catalog screens: usage, hierarchy and protection reasons. */
export const CATALOG_HELPER_MESSAGES = defineMessages(
  {
    noUsage: 'Sin incidencias',
    oneUsage: '1 incidencia',
    manyUsage: (count: number) => `${count} incidencias`,
    epicLevel: 'Nivel épica',
    subtaskLevel: 'Nivel subtarea',
    epicRequired: 'La épica es obligatoria y no se puede eliminar.',
    subtaskRequired: 'La subtarea es obligatoria y no se puede eliminar.',
    onlyItem: 'Es el único elemento del catálogo.',
  },
  {
    noUsage: 'No issues',
    oneUsage: '1 issue',
    manyUsage: (count: number) => `${count} issues`,
    epicLevel: 'Epic level',
    subtaskLevel: 'Subtask level',
    epicRequired: 'The epic is required and cannot be deleted.',
    subtaskRequired: 'The subtask is required and cannot be deleted.',
    onlyItem: 'It is the only item in the catalog.',
  },
);

export type CatalogTexts = (typeof CATALOG_COPY_MESSAGES)['es'];
export type CatalogHelperTexts = (typeof CATALOG_HELPER_MESSAGES)['es'];
