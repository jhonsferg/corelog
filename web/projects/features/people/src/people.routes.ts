import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { PEOPLE_ROUTE_MESSAGES } from './people.messages';

/**
 * People directory and person cards, mounted by the workspace app under /workspace/people.
 * Paths are relative to the mount point.
 */
export const PEOPLE_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(PEOPLE_ROUTE_MESSAGES)().directory,
    loadComponent: () => import('./people-page/people-page').then((m) => m.PeoplePage),
  },
  {
    path: ':id',
    title: () => injectMessages(PEOPLE_ROUTE_MESSAGES)().person,
    loadComponent: () => import('./person-page/person-page').then((m) => m.PersonPage),
  },
];
