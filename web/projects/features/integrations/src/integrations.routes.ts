import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { GIT_CONNECTIONS_PAGE_MESSAGES } from './git/git-connections-page.messages';

/** Organization webhooks, mounted by the admin app under /organization/webhooks. */
export const ORG_WEBHOOKS_ROUTES: Routes = [
  {
    path: '',
    title: 'Webhooks',
    loadComponent: () => import('./webhooks/webhooks-page').then((m) => m.WebhooksPage),
  },
];

/** Git connections of a project, mounted by the workspace in the project settings (integrations section). */
export const PROJECT_GIT_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(GIT_CONNECTIONS_PAGE_MESSAGES)().pageTitle,
    loadComponent: () => import('./git/git-connections-page').then((m) => m.GitConnectionsPage),
  },
];
