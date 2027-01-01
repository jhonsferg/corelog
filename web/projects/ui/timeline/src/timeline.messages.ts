import { defineMessages } from '@corelog/core';

export const TIMELINE_MESSAGES = defineMessages(
  {
    label: 'Línea de tiempo',
    columnTitle: 'Épicas',
    drag: 'Arrastra para reordenar',
    moveUp: (title: string) => 'Subir ' + title,
    moveDown: (title: string) => 'Bajar ' + title,
    up: 'Subir',
    down: 'Bajar',
    today: 'Hoy',
    bands: 'Versiones y sprints',
  },
  {
    label: 'Timeline',
    columnTitle: 'Epics',
    drag: 'Drag to reorder',
    moveUp: (title: string) => 'Move up ' + title,
    moveDown: (title: string) => 'Move down ' + title,
    up: 'Move up',
    down: 'Move down',
    today: 'Today',
    bands: 'Versions and sprints',
  },
);
