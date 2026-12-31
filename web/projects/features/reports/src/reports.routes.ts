import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { REPORT_PAGE_MESSAGES } from './report-page/report-page.messages';
import { REPORTS_HUB_MESSAGES } from './reports-hub-page/reports-hub-page.messages';

/**
 * Reports of a project, children of the project workspace: the hub at `reports` and one report at
 * `reports/:kind`. The report parameters travel in the query string, so a report URL can be shared.
 */
export const REPORTS_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(REPORTS_HUB_MESSAGES)().title,
    loadComponent: () =>
      import('./reports-hub-page/reports-hub-page').then((m) => m.ReportsHubPage),
  },
  {
    path: ':kind',
    title: () => injectMessages(REPORT_PAGE_MESSAGES)().fallbackTitle,
    loadComponent: () => import('./report-page/report-page').then((m) => m.ReportPage),
  },
];
