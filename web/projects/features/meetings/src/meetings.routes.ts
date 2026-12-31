import { Routes } from '@angular/router';

/**
 * Video meetings of the active organization, mounted by the workspace app under /workspace/meetings.
 * The list creates and shares rooms; the room screen joins one by its slug.
 */
export const MEETINGS_ROUTES: Routes = [
  {
    path: '',
    title: 'Reuniones',
    loadComponent: () => import('./meetings-page/meetings-page').then((m) => m.MeetingsPage),
  },
  {
    path: ':slug',
    title: 'Reunión',
    loadComponent: () =>
      import('./meeting-room-page/meeting-room-page').then((m) => m.MeetingRoomPage),
  },
];
