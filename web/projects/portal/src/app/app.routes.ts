import { Routes } from '@angular/router';

import { authGuard, externalPath, guestGuard, injectMessages } from '@corelog/core';
import { AUTH_ROUTES } from '@corelog/features/auth';
import { ONBOARDING_ROUTES } from '@corelog/features/organizations';
import { PORTAL_MESSAGES } from './portal.messages';
import { landingGuard } from './routing/landing.guard';

/** Pages that only signed-out users may open. The invitation preview is public. */
const GUEST_ONLY_PATHS = new Set(['login', 'register']);

/**
 * Portal routes at the origin root: sign-in, registration, invitation preview (public) and the
 * onboarding wizard (signed in, outside the app shell). Everything else is a not-found page.
 */
export const routes: Routes = [
  { path: '', pathMatch: 'full', canActivate: [landingGuard], children: [] },
  ...AUTH_ROUTES.map((route) => {
    const guestOnly = GUEST_ONLY_PATHS.has(route.path ?? '');
    return guestOnly ? { ...route, canActivate: [guestGuard] } : route;
  }),
  {
    path: 'onboarding',
    canActivate: [authGuard],
    canActivateChild: [authGuard],
    children: ONBOARDING_ROUTES,
  },
  // Meeting invitations are /m/<room>; the room screen lives in the workspace.
  externalPath('m/**', (url) => url.replace(/^\/m\//, '/workspace/meetings/')),
  {
    path: '**',
    title: () => injectMessages(PORTAL_MESSAGES)().notFound,
    loadComponent: () => import('./portal-not-found').then((m) => m.PortalNotFound),
  },
];
