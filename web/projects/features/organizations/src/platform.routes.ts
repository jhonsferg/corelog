import { Routes } from '@angular/router';

import { requirePlatformAdminGuard } from '@corelog/core';

import { routeTitle } from './route-title';

/** Platform administration pages, mounted under /organization. Platform administrators only. */
export const PLATFORM_ADMIN_ROUTES: Routes = [
  {
    path: 'email-outbox',
    title: routeTitle('emailOutbox'),
    canActivate: [requirePlatformAdminGuard],
    loadComponent: () => import('./platform/email-outbox-page').then((m) => m.EmailOutboxPage),
  },
  {
    path: 'jobs',
    title: routeTitle('scheduledJobs'),
    canActivate: [requirePlatformAdminGuard],
    loadComponent: () => import('./platform/scheduled-jobs-page').then((m) => m.ScheduledJobsPage),
  },
];
