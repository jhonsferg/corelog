import { Routes } from '@angular/router';
import { injectMessages } from '@corelog/core';

import { AUTH_ROUTE_MESSAGES } from './auth-routes.messages';

/**
 * Public sign-in area: sign-in, account creation and invitation preview.
 * Paths are relative to the mount point chosen by the portal app.
 */
export const AUTH_ROUTES: Routes = [
  {
    path: 'login',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().login,
    loadComponent: () => import('./login-page/login-page').then((m) => m.LoginPage),
  },
  {
    path: 'register',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().register,
    loadComponent: () => import('./register-page/register-page').then((m) => m.RegisterPage),
  },
  {
    path: 'forgot-password',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().forgotPassword,
    loadComponent: () =>
      import('./forgot-password-page/forgot-password-page').then((m) => m.ForgotPasswordPage),
  },
  {
    path: 'reset-password',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().resetPassword,
    loadComponent: () =>
      import('./reset-password-page/reset-password-page').then((m) => m.ResetPasswordPage),
  },
  {
    path: 'verify-email',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().verifyEmail,
    loadComponent: () =>
      import('./verify-email-page/verify-email-page').then((m) => m.VerifyEmailPage),
  },
  {
    path: 'invite/:token',
    title: () => injectMessages(AUTH_ROUTE_MESSAGES)().invite,
    loadComponent: () =>
      import('./invite-accept-page/invite-accept-page').then((m) => m.InviteAcceptPage),
  },
];
