import { Routes } from '@angular/router';
import { injectMessages, unsavedChangesGuard } from '@corelog/core';

import { DASHBOARD_ROUTE_MESSAGES } from './dashboard.messages';

/**
 * Personal dashboard, mounted by the workspace app under /workspace/dashboard. Paths are relative to
 * the mount point chosen by the app.
 */
export const DASHBOARD_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(DASHBOARD_ROUTE_MESSAGES)().summary,
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () => import('./dashboard-page/dashboard-page').then((m) => m.DashboardPage),
  },
];

/** Manager of dashboards and any single dashboard, mounted under /workspace/dashboards. */
export const DASHBOARDS_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(DASHBOARD_ROUTE_MESSAGES)().dashboards,
    loadComponent: () => import('./dashboards-page/dashboards-page').then((m) => m.DashboardsPage),
  },
  {
    path: ':id',
    title: () => injectMessages(DASHBOARD_ROUTE_MESSAGES)().dashboard,
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () => import('./dashboard-page/dashboard-page').then((m) => m.DashboardPage),
  },
];
