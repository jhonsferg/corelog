import { defineMessages } from '@corelog/core';

export const AUTH_CALLBACK_MESSAGES = defineMessages(
  {
    title: 'Iniciando sesión',
    subtitle: 'Estamos terminando de abrir tu sesión.',
    failedTitle: 'No pudimos abrir tu sesión',
    failedSubtitle:
      'El proveedor respondió, pero tu sesión no se pudo abrir. Inicia sesión de nuevo.',
    backToSignIn: 'Volver al inicio de sesión',
  },
  {
    title: 'Signing you in',
    subtitle: 'We are finishing opening your session.',
    failedTitle: 'We could not open your session',
    failedSubtitle:
      'The provider answered, but your session could not be opened. Sign in again.',
    backToSignIn: 'Back to sign in',
  },
);
