import { defineMessages } from '@corelog/core';

export const NOTIFICATIONS_BELL_MESSAGES = defineMessages(
  {
    notifications: 'Notificaciones',
    unread: (count: number) => `Notificaciones, ${count} sin leer`,
    heading: 'Notificaciones',
    markAll: 'Marcar todas',
    empty: 'Sin notificaciones',
  },
  {
    notifications: 'Notifications',
    unread: (count: number) => `Notifications, ${count} unread`,
    heading: 'Notifications',
    markAll: 'Mark all',
    empty: 'No notifications',
  },
);
