import { Routes } from '@angular/router';

/** Kanban boards of the active organization, mounted by the workspace app under /workspace/kanban. */
export const KANBAN_ROUTES: Routes = [
  {
    path: '',
    title: 'Kanban',
    loadComponent: () => import('./boards-page/boards-page').then((m) => m.BoardsPage),
  },
  {
    path: ':boardId',
    title: 'Tablero Kanban',
    loadComponent: () => import('./board-page/board-page').then((m) => m.BoardPage),
  },
];
