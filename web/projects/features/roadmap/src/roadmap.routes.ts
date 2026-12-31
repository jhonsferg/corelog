import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { ROADMAP_PAGE_MESSAGES } from './roadmap-page/roadmap-page.messages';

/**
 * Roadmap of a project. It is a child of the project workspace, which resolves the project from the
 * `:key` route parameter, so the path is relative to `/projects/:key`.
 */
export const ROADMAP_ROUTES: Routes = [
  {
    path: 'roadmap',
    title: () => injectMessages(ROADMAP_PAGE_MESSAGES)().title,
    loadComponent: () => import('./roadmap-page/roadmap-page').then((m) => m.RoadmapPage),
  },
];
