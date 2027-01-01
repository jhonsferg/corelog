import { defineMessages } from '@corelog/core';

/** Texts of the `error` codes that the API puts in the sign-in address after a provider sign-in. */
export const FEDERATED_ERROR_MESSAGES = defineMessages(
  {
    accountExists:
      'Ya existe una cuenta con este correo. Inicia sesión con tu contraseña y vincula el proveedor desde tu perfil.',
    providerDenied:
      'Cancelaste el inicio de sesión con el proveedor. Puedes intentarlo de nuevo.',
    emailUnverified:
      'El proveedor no confirmó tu correo electrónico. Verifícalo allí e inténtalo de nuevo.',
    accountDisabled:
      'Tu cuenta está desactivada. Pide a un administrador de tu organización que la reactive.',
    signInFailed: 'No se pudo iniciar sesión con el proveedor. Inténtalo de nuevo.',
    linkFailed: 'No se pudo vincular la cuenta. Inténtalo de nuevo desde tu perfil.',
  },
  {
    accountExists:
      'An account with this email already exists. Sign in with your password and link the provider from your profile.',
    providerDenied: 'You cancelled the sign-in with the provider. You can try again.',
    emailUnverified:
      'The provider did not confirm your email. Verify it there and try again.',
    accountDisabled:
      'Your account is disabled. Ask an administrator of your organization to reactivate it.',
    signInFailed: 'Could not sign in with the provider. Try again.',
    linkFailed: 'Could not link the account. Try again from your profile.',
  },
);

export type FederatedErrorKey = keyof typeof FEDERATED_ERROR_MESSAGES.es;

/** Maps each `error` code of the sign-in address to its text. Unknown codes show nothing. */
export const FEDERATED_ERROR_KEYS: Readonly<Partial<Record<string, FederatedErrorKey>>> = {
  account_exists: 'accountExists',
  provider_denied: 'providerDenied',
  email_unverified: 'emailUnverified',
  account_disabled: 'accountDisabled',
  sign_in_failed: 'signInFailed',
  link_failed: 'linkFailed',
};
