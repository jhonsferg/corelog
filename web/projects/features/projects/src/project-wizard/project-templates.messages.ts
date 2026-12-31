import { defineMessages } from '@corelog/core';

/** Names and explanations of the project templates. The statuses and issue types stay as the server applies them. */
export const PROJECT_TEMPLATE_MESSAGES = defineMessages(
  {
    scrum: {
      label: 'Scrum',
      description: 'Backlog, sprints y tablero para equipos que planifican por iteraciones.',
    },
    kanban: {
      label: 'Kanban',
      description: 'Tablero de flujo continuo, sin sprints.',
    },
    task_tracking: {
      label: 'Seguimiento de tareas',
      description: 'Flujo simple de tres estados para listas de tareas, sin sprints.',
    },
    bug_tracking: {
      label: 'Seguimiento de errores',
      description: 'Tipos centrados en errores y un flujo de cinco estados.',
    },
  },
  {
    scrum: {
      label: 'Scrum',
      description: 'Backlog, sprints and board for teams that plan by iterations.',
    },
    kanban: {
      label: 'Kanban',
      description: 'Continuous flow board, without sprints.',
    },
    task_tracking: {
      label: 'Task tracking',
      description: 'A simple three-status flow for task lists, without sprints.',
    },
    bug_tracking: {
      label: 'Bug tracking',
      description: 'Types focused on bugs and a five-status flow.',
    },
  },
);
