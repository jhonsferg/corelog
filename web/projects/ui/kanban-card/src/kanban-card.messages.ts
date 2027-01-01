import { defineMessages } from '@corelog/core';

export const KANBAN_CARD_MESSAGES = defineMessages(
  {
    flagged: 'Con impedimento',
    moveTo: 'Mover a',
    moveToColumn: 'Mover a otra columna',
    moveCard: (key: string) => 'Mover ' + key + ' a otra columna',
    priority: (name: string) => 'Prioridad: ' + name,
    priorityName: (name: string) => 'Prioridad ' + name,
    subtasksDone: (done: number, total: number) => `${done} de ${total} subtareas terminadas`,
    subtasks: (done: number, total: number) => `${done} de ${total} subtareas`,
    points: (points: number) => `${points} puntos`,
    unassigned: 'Sin responsable',
  },
  {
    flagged: 'Blocked',
    moveTo: 'Move to',
    moveToColumn: 'Move to another column',
    moveCard: (key: string) => 'Move ' + key + ' to another column',
    priority: (name: string) => 'Priority: ' + name,
    priorityName: (name: string) => 'Priority ' + name,
    subtasksDone: (done: number, total: number) => `${done} of ${total} subtasks done`,
    subtasks: (done: number, total: number) => `${done} of ${total} subtasks`,
    points: (points: number) => `${points} points`,
    unassigned: 'Unassigned',
  },
);
