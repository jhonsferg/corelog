import { defineMessages } from '@corelog/core';

export const FEDERATED_BUTTONS_MESSAGES = defineMessages(
  {
    group: 'Iniciar sesión con un proveedor',
    continueWith: (name: string) => `Continuar con ${name}`,
  },
  {
    group: 'Sign in with a provider',
    continueWith: (name: string) => `Continue with ${name}`,
  },
);
