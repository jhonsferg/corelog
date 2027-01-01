import { defineMessages } from '@corelog/core';

export const CONSENT_GATE_MESSAGES = defineMessages(
  {
    heading: 'Actualizamos nuestros documentos legales',
    subtitle: 'Para seguir usando CoreLog, lee y acepta la versión vigente.',
    read: 'He leído y acepto',
    version: (version: string) => `(versión ${version})`,
    logout: 'Cerrar sesión',
    accept: 'Aceptar y continuar',
    saveFailed: 'No se pudo registrar tu aceptación. Inténtalo de nuevo.',
  },
  {
    heading: 'We updated our legal documents',
    subtitle: 'To keep using CoreLog, read and accept the current version.',
    read: 'I have read and accept',
    version: (version: string) => `(version ${version})`,
    logout: 'Sign out',
    accept: 'Accept and continue',
    saveFailed: 'Your acceptance could not be recorded. Try again.',
  },
);
