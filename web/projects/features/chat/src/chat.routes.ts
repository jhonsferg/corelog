import { Routes } from '@angular/router';

/** Chat of the active organization, mounted by the workspace app under /workspace/chat. */
export const CHAT_ROUTES: Routes = [
  {
    path: '',
    title: 'Chat',
    loadComponent: () => import('./chat-page/chat-page').then((m) => m.ChatPage),
  },
];
