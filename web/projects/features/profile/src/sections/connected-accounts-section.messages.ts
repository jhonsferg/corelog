import { defineMessages } from '@corelog/core';

export const CONNECTED_ACCOUNTS_MESSAGES = defineMessages(
  {
    title: 'Cuentas conectadas',
    description: 'Inicia sesión con estos proveedores sin escribir tu contraseña.',
    unavailable:
      'No pudimos cargar tus cuentas conectadas. Recarga la página para intentarlo de nuevo.',
    linkedAs: (email: string) => `Vinculada como ${email}`,
    notLinked: 'No vinculada',
    link: 'Vincular',
    unlink: 'Desvincular',
    linkAria: (name: string) => `Vincular ${name}`,
    unlinkAria: (name: string) => `Desvincular ${name}`,
    unlinkTitle: 'Desvincular cuenta',
    unlinkDescription: (name: string) =>
      `Dejarás de poder iniciar sesión con ${name}. Puedes volver a vincularla cuando quieras.`,
    unlinkConfirm: 'Desvincular',
    cancel: 'Cancelar',
    linked: (name: string) => `${name} quedó vinculada a tu cuenta.`,
    unlinked: (name: string) => `${name} se desvinculó de tu cuenta.`,
    linkFailed: 'No se pudo vincular la cuenta. Inténtalo de nuevo.',
    reauth: 'Por seguridad, cierra sesión y vuelve a entrar para vincular una cuenta.',
    unlinkFailed: 'No se pudo desvincular la cuenta. Inténtalo de nuevo.',
    lastMethod:
      'No puedes desvincular tu único método para entrar. Crea una contraseña o vincula otra cuenta primero.',
  },
  {
    title: 'Connected accounts',
    description: 'Sign in with these providers without typing your password.',
    unavailable: 'We could not load your connected accounts. Reload the page to try again.',
    linkedAs: (email: string) => `Linked as ${email}`,
    notLinked: 'Not linked',
    link: 'Link',
    unlink: 'Unlink',
    linkAria: (name: string) => `Link ${name}`,
    unlinkAria: (name: string) => `Unlink ${name}`,
    unlinkTitle: 'Unlink account',
    unlinkDescription: (name: string) =>
      `You will no longer be able to sign in with ${name}. You can link it again at any time.`,
    unlinkConfirm: 'Unlink',
    cancel: 'Cancel',
    linked: (name: string) => `${name} is now linked to your account.`,
    unlinked: (name: string) => `${name} was unlinked from your account.`,
    linkFailed: 'Could not link the account. Try again.',
    reauth: 'For your security, sign out and sign in again to link an account.',
    unlinkFailed: 'Could not unlink the account. Try again.',
    lastMethod:
      'You cannot unlink your only way to sign in. Create a password or link another account first.',
  },
);
