import { defineMessages } from '@corelog/core';

/** Texts of the conversation list. */
export const CHAT_LIST_MESSAGES = defineMessages(
  {
    title: 'Conversaciones',
    failed: 'No se pudieron cargar las conversaciones.',
    emptyTitle: 'Aún no tienes conversaciones',
    emptyDescription:
      'Empieza un mensaje directo, crea un grupo o un canal, o únete a un canal público.',
    newConversation: 'Nueva conversación',
    publicChannels: 'Canales públicos',
    publicBadge: 'Público',
    mentions: (count: number) => `${count} menciones sin leer`,
    unread: (count: number) => `${count} mensajes sin leer`,
    loadMore: 'Cargar más',
  },
  {
    title: 'Conversations',
    failed: 'The conversations could not be loaded.',
    emptyTitle: 'You have no conversations yet',
    emptyDescription:
      'Start a direct message, create a group or a channel, or join a public channel.',
    newConversation: 'New conversation',
    publicChannels: 'Public channels',
    publicBadge: 'Public',
    mentions: (count: number) => `${count} unread mentions`,
    unread: (count: number) => `${count} unread messages`,
    loadMore: 'Load more',
  },
);
