import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { CALENDAR_PAGE_MESSAGES } from './calendar-page/calendar-page.messages';

/** Combined calendar of the signed-in user, mounted by the workspace app under /workspace/calendar. */
export const CALENDAR_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(CALENDAR_PAGE_MESSAGES)().title,
    loadComponent: () => import('./calendar-page/calendar-page').then((m) => m.CalendarPage),
  },
];
