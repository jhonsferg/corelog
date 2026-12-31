import { inject } from '@angular/core';
import { Routes } from '@angular/router';
import { LanguageService } from '@corelog/core';

import { MEETINGS_TITLES } from './meetings.messages';

/**
 * Video meetings of the active organization, mounted by the workspace app under /workspace/meetings.
 * The list creates and shares rooms; the room screen joins one by its slug.
 */
export const MEETINGS_ROUTES: Routes = [
  {
    path: '',
    title: () => MEETINGS_TITLES[inject(LanguageService).language()].list,
    loadComponent: () => import('./meetings-page/meetings-page').then((m) => m.MeetingsPage),
  },
  {
    path: ':slug',
    title: () => MEETINGS_TITLES[inject(LanguageService).language()].room,
    loadComponent: () =>
      import('./meeting-room-page/meeting-room-page').then((m) => m.MeetingRoomPage),
  },
];
