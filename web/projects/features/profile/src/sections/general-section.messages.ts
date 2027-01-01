import { defineMessages } from '@corelog/core';

export const GENERAL_SECTION_MESSAGES = defineMessages(
  {
    photoTitle: 'Foto de perfil',
    photoDescription: 'Así te ven tus compañeros en incidencias y menciones.',
    summaryLabel: 'Resumen de la cuenta',
    roles: { admin: 'Administrador', user: 'Usuario' },
    memberSince: (date: string) => `Miembro desde ${date}`,
    memberSincePattern: 'dd/MM/yyyy',
    dataTitle: 'Datos personales',
    dataDescription: 'Tu nombre y tu cargo son los que ven tus compañeros.',
    saved: 'Perfil actualizado',
    saveFailed: 'No se pudo actualizar el perfil',
  },
  {
    photoTitle: 'Profile photo',
    photoDescription: 'This is how your colleagues see you in issues and mentions.',
    summaryLabel: 'Account summary',
    roles: { admin: 'Administrator', user: 'User' },
    memberSince: (date: string) => `Member since ${date}`,
    memberSincePattern: 'MM/dd/yyyy',
    dataTitle: 'Personal details',
    dataDescription: 'Your name and job title are what your colleagues see.',
    saved: 'Profile updated',
    saveFailed: 'The profile could not be updated',
  },
);
