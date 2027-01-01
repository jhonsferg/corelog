import { Routes } from '@angular/router';

import { injectMessages, unsavedChangesGuard } from '@corelog/core';

import { TEAMS_ROUTE_MESSAGES } from './teams.messages';

/**
 * Team pages: the list at the mount point and the team detail at `:id`.
 * Paths are relative to the mount point chosen by the workspace app.
 */
export const TEAMS_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(TEAMS_ROUTE_MESSAGES)().list,
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () => import('./teams-page/teams-page').then((m) => m.TeamsPage),
  },
  {
    path: ':id',
    title: () => injectMessages(TEAMS_ROUTE_MESSAGES)().team,
    canDeactivate: [unsavedChangesGuard],
    loadComponent: () => import('./team-page/team-page').then((m) => m.TeamPage),
  },
];
