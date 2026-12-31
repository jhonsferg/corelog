import { defineMessages } from '@corelog/core';

/** Texts of the chat screen. */
export const CHAT_PAGE_MESSAGES = defineMessages(
  {
    title: 'Chat',
    subtitle: 'Mensajes directos, grupos y canales de tu organización.',
    publicChannels: 'Canales públicos',
    newConversation: 'Nueva conversación',
    pickOrgTitle: 'Elige una organización',
    pickOrgDescription:
      'El chat pertenece a una organización. Selecciona una para ver sus conversaciones.',
    offline: 'Sin conexión en tiempo real: los mensajes nuevos llegarán al reconectar.',
  },
  {
    title: 'Chat',
    subtitle: 'Direct messages, groups and channels of your organization.',
    publicChannels: 'Public channels',
    newConversation: 'New conversation',
    pickOrgTitle: 'Choose an organization',
    pickOrgDescription:
      'Chat belongs to an organization. Select one to see its conversations.',
    offline: 'No real-time connection: new messages will arrive when you reconnect.',
  },
);
