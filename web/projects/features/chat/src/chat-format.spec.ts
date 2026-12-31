import type { ChatConversation, ChatMessage } from '@corelog/core';

import {
  arrivedAfter,
  buildTimeline,
  conversationTitle,
  dayLabel,
  mergeMessages,
  unreadLabel,
} from './chat-format';

function message(
  id: string,
  seq: number,
  at: Date,
  authorId = 'u1',
  kind: 'user' | 'system' = 'user',
): ChatMessage {
  return {
    id,
    conversationId: 'c1',
    seq,
    author: { id: authorId, name: authorId },
    kind,
    body: id,
    deleted: false,
    parentId: null,
    threadReplyCount: 0,
    version: 1,
    editedAt: null,
    createdAt: at.toISOString(),
    mentions: [],
    reactions: [],
  };
}

describe('chat-format', () => {
  const now = new Date(2026, 11, 31, 18, 0);

  it('labels the day of a message as today or yesterday before the long date', () => {
    expect(dayLabel(new Date(2026, 11, 31, 8, 0), now)).toBe('Hoy');
    expect(dayLabel(new Date(2026, 11, 30, 23, 0), now)).toBe('Ayer');
    expect(dayLabel(new Date(2026, 11, 20, 9, 0), now)).not.toBe('Hoy');
  });

  it('adds a day separator and marks continuations of the same author', () => {
    const messages = [
      message('a', 1, new Date(2026, 11, 30, 10, 0)),
      message('b', 2, new Date(2026, 11, 31, 9, 0)),
      message('c', 3, new Date(2026, 11, 31, 9, 2)),
      message('d', 4, new Date(2026, 11, 31, 9, 30)),
      message('e', 5, new Date(2026, 11, 31, 9, 31), 'u2'),
    ];
    const entries = buildTimeline(messages, now);
    const summary = entries.map((entry) =>
      entry.kind === 'day' ? `day:${entry.key}` : `${entry.message.id}:${entry.continuation}`,
    );
    expect(summary).toEqual([
      'day:day-2026-12-30',
      'a:false',
      'day:day-2026-12-31',
      'b:false',
      'c:true',
      'd:false',
      'e:false',
    ]);
  });

  it('never groups system messages', () => {
    const entries = buildTimeline(
      [
        message('s1', 1, new Date(2026, 11, 31, 9, 0), 'u1', 'system'),
        message('s2', 2, new Date(2026, 11, 31, 9, 1), 'u1', 'system'),
      ],
      now,
    );
    const messagesOnly = entries.filter((entry) => entry.kind === 'message');
    expect(messagesOnly.map((entry) => entry.kind === 'message' && entry.continuation)).toEqual([
      false,
      false,
    ]);
  });

  it('merges by id and keeps the messages in seq order', () => {
    const at = new Date(2026, 11, 31, 9, 0);
    const merged = mergeMessages(
      [message('b', 2, at), message('a', 1, at)],
      [{ ...message('b', 2, at), body: 'editado' }, message('c', 3, at)],
    );
    expect(merged.map((item) => item.id)).toEqual(['a', 'b', 'c']);
    expect(merged[1].body).toBe('editado');
  });

  it('names a direct conversation after the other person', () => {
    const dm = { kind: 'dm', name: '' } as ChatConversation;
    expect(conversationTitle(dm, 'Ana Pérez')).toBe('Ana Pérez');
    expect(conversationTitle(dm, null)).toBe('Mensaje directo');
    expect(conversationTitle({ kind: 'channel', name: 'general' } as ChatConversation, null)).toBe(
      'general',
    );
  });

  it('lists only the messages newer than the given seq', () => {
    const at = new Date(2026, 11, 31, 9, 0);
    const messages = [message('a', 1, at), message('b', 2, at), message('c', 3, at)];
    expect(arrivedAfter(messages, 1).map((item) => item.id)).toEqual(['b', 'c']);
    expect(arrivedAfter(messages, 3)).toEqual([]);
    expect(arrivedAfter([], 0)).toEqual([]);
  });

  it('caps the unread badge at 99+', () => {
    expect(unreadLabel(7)).toBe('7');
    expect(unreadLabel(150)).toBe('99+');
  });
});
