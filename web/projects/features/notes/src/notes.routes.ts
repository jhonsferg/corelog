import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { NOTES_PAGE_MESSAGES } from './notes-page/notes-page.messages';

/**
 * Personal notes of the signed-in user, mounted by the workspace app under /workspace/notes.
 * Paths are relative to the mount point. `?note=<id>` opens that note in the editor.
 */
export const NOTES_ROUTES: Routes = [
  {
    path: '',
    title: () => injectMessages(NOTES_PAGE_MESSAGES)().title,
    loadComponent: () => import('./notes-page/notes-page').then((m) => m.NotesPage),
  },
];
