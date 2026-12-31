import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { FILTERS_PAGE_MESSAGES } from './filters-page/filters-page.messages';

/** Saved filters manager, mounted by the workspace app under /workspace/filters. */
export const FILTERS_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(FILTERS_PAGE_MESSAGES)().title,
    loadComponent: () => import('./filters-page/filters-page').then((m) => m.FiltersPage),
  },
];
