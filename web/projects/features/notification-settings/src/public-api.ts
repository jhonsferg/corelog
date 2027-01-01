import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { NOTIFICATION_SETTINGS_ROUTE_MESSAGES } from './notification-settings.messages';

export { ProjectNotificationsPage } from './pages/project-notifications-page';
export { OrgNotificationsPage } from './pages/org-notifications-page';
export { SchemeEditor } from './scheme-editor/scheme-editor';

export const ORG_NOTIFICATION_ROUTES: Routes = [
  {
    path: 'notifications',
    title: () => injectMessages(NOTIFICATION_SETTINGS_ROUTE_MESSAGES)().orgNotifications,
    loadComponent: () =>
      import('./pages/org-notifications-page').then((m) => m.OrgNotificationsPage),
  },
];
