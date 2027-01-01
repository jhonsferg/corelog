import { defineMessages } from '@corelog/core';

export const PROJECT_NOTIFICATIONS_PAGE_MESSAGES = defineMessages(
  {
    sectionTitle: 'Notificaciones',
    sectionAria: 'Notificaciones del proyecto',
    sectionDescription: 'Quién recibe un aviso cuando ocurre algo en el proyecto y por qué canal.',
    forbidden:
      'Solo los líderes del proyecto pueden ver y cambiar quién recibe los avisos. Tus propias ' +
      'preferencias están en tu perfil, en «Notificaciones».',
  },
  {
    sectionTitle: 'Notifications',
    sectionAria: 'Project notifications',
    sectionDescription:
      'Who receives a notice when something happens in the project, and through which channel.',
    forbidden:
      'Only project leads can see and change who receives notices. Your own preferences are in ' +
      'your profile, under "Notifications".',
  },
);
