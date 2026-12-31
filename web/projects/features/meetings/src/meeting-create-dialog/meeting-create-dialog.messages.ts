import { defineMessages } from '@corelog/core';

/** Texts of the new meeting dialog. */
export const MEETING_CREATE_MESSAGES = defineMessages(
  {
    heading: 'Nueva reunión',
    subtitle: 'Crea una sala de video para tu organización.',
    type: 'Tipo',
    title: 'Título',
    start: 'Inicio',
    passcode: 'Código de acceso (opcional)',
    passcodeHint: 'Quien entre como invitado tendrá que escribirlo.',
    needOrganization: 'Elige una organización para crear reuniones.',
    cancel: 'Cancelar',
    create: 'Crear reunión',
    hintInstant: 'Una sala para empezar ahora. Compartes el enlace y entras.',
    hintScheduled: 'Una sala con fecha y hora de inicio.',
    hintPersistent: 'Una sala fija que puedes reutilizar cuando quieras.',
  },
  {
    heading: 'New meeting',
    subtitle: 'Create a video room for your organization.',
    type: 'Type',
    title: 'Title',
    start: 'Start',
    passcode: 'Passcode (optional)',
    passcodeHint: 'Guests will have to type it to join.',
    needOrganization: 'Choose an organization to create meetings.',
    cancel: 'Cancel',
    create: 'Create meeting',
    hintInstant: 'A room to start now. You share the link and join.',
    hintScheduled: 'A room with a start date and time.',
    hintPersistent: 'A permanent room you can reuse whenever you like.',
  },
);
