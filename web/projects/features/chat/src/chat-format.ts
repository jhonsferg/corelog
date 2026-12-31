import type { ChatConversation, ChatConversationKind, ChatMessage, Language } from '@corelog/core';

import { CHAT_FORMAT_MESSAGES } from './chat-format.messages';

/** Messages by the same author this close together share one header. */
export const CONTINUATION_WINDOW_MS = 5 * 60 * 1000;

export type ChatTimelineEntry =
  | { readonly kind: 'day'; readonly key: string; readonly label: string }
  | {
      readonly kind: 'message';
      readonly key: string;
      readonly message: ChatMessage;
      /** True when the header (author and time) is left out because the previous message is the same author. */
      readonly continuation: boolean;
    };

/** The name of a conversation kind in the given language. */
export function chatKindLabel(kind: ChatConversationKind, language: Language = 'es'): string {
  return CHAT_FORMAT_MESSAGES[language].kinds[kind];
}

/** Local calendar day as yyyy-MM-dd, the key of day separators. */
export function dayKey(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${month}-${day}`;
}

/** Label of a day separator: "Hoy", "Ayer" or the long date, in the given language. */
export function dayLabel(date: Date, now: Date, language: Language = 'es'): string {
  const texts = CHAT_FORMAT_MESSAGES[language];
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  if (dayKey(date) === dayKey(now)) return texts.today;
  if (dayKey(date) === dayKey(yesterday)) return texts.yesterday;
  return date.toLocaleDateString(language, { weekday: 'long', day: 'numeric', month: 'long' });
}

/** Hour and minute of a timestamp, in the local time zone. */
export function timeLabel(iso: string, language: Language = 'es'): string {
  return new Date(iso).toLocaleTimeString(language, { hour: '2-digit', minute: '2-digit' });
}

/** Name of a conversation in lists and headers. Direct messages are named after the other person. */
export function conversationTitle(
  conversation: ChatConversation,
  partnerName: string | null,
  language: Language = 'es',
): string {
  if (conversation.kind === 'dm') {
    return partnerName ?? chatKindLabel('dm', language);
  }
  return conversation.name;
}

/** Messages sorted by seq, with the newer copy of any id replacing the older one. */
export function mergeMessages(
  current: readonly ChatMessage[],
  incoming: readonly ChatMessage[],
): ChatMessage[] {
  const byId = new Map<string, ChatMessage>();
  for (const message of current) byId.set(message.id, message);
  for (const message of incoming) byId.set(message.id, message);
  return [...byId.values()].sort((a, b) => a.seq - b.seq);
}

/**
 * The messages of a conversation as the screen draws them: a separator before each day and a
 * continuation flag on a message that follows one of the same author within the window.
 * System messages always show their own line.
 */
export function buildTimeline(
  messages: readonly ChatMessage[],
  now: Date,
  language: Language = 'es',
): ChatTimelineEntry[] {
  const entries: ChatTimelineEntry[] = [];
  let previous: ChatMessage | null = null;
  let previousDay = '';
  for (const message of messages) {
    const created = new Date(message.createdAt);
    const day = dayKey(created);
    if (day !== previousDay) {
      entries.push({
        kind: 'day',
        key: `day-${day}`,
        label: dayLabel(created, now, language),
      });
      previousDay = day;
      previous = null;
    }
    const continuation =
      previous !== null &&
      message.kind === 'user' &&
      previous.kind === 'user' &&
      previous.author.id === message.author.id &&
      created.getTime() - new Date(previous.createdAt).getTime() <= CONTINUATION_WINDOW_MS;
    entries.push({ kind: 'message', key: message.id, message, continuation });
    previous = message;
  }
  return entries;
}

/** The messages whose seq is above the given one: the ones that arrived after it. */
export function arrivedAfter(messages: readonly ChatMessage[], seq: number): ChatMessage[] {
  return messages.filter((message) => message.seq > seq);
}

/** Text of the unread badge. The caller shows the badge only when the count is above zero. */
export function unreadLabel(count: number): string {
  return count > 99 ? '99+' : String(count);
}
