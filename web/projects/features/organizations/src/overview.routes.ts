import { Routes } from '@angular/router';

import { routeTitle } from './route-title';

/** Landing of the organization administration, mounted under /organization. */
export const ORG_OVERVIEW_ROUTES: Routes = [
  {
    path: 'overview',
    title: routeTitle('overview'),
    loadComponent: () => import('./overview/org-overview-page').then((m) => m.OrgOverviewPage),
  },
];
