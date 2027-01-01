import { defineMessages } from '@corelog/core';

export const USER_MENU_MESSAGES = defineMessages(
  {
    roles: { admin: 'Administrador', user: 'Usuario' },
    themes: { light: 'Claro', dark: 'Oscuro', system: 'Sistema' },
    account: (name: string) => `Cuenta de ${name}`,
    menuOf: (name: string) => `Menú de ${name}`,
    yourAccount: 'Tu cuenta',
    theme: 'Tema',
    profile: 'Mi perfil',
    compactDensity: 'Densidad compacta',
    shortcuts: 'Atajos de teclado',
    signOut: 'Cerrar sesión',
  },
  {
    roles: { admin: 'Administrator', user: 'User' },
    themes: { light: 'Light', dark: 'Dark', system: 'System' },
    account: (name: string) => `Account of ${name}`,
    menuOf: (name: string) => `Menu of ${name}`,
    yourAccount: 'Your account',
    theme: 'Theme',
    profile: 'My profile',
    compactDensity: 'Compact density',
    shortcuts: 'Keyboard shortcuts',
    signOut: 'Sign out',
  },
);
