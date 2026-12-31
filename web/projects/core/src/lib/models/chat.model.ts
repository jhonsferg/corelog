/** Chat of an organization: direct messages, groups and channels (see docs/chat.md). */

export type ChatConversationKind = 'dm' | 'group' | 'channel';
export type ChatVisibility = 'public' | 'private';
export type ChatRole = 'owner' | 'member';
export type ChatNotifyLevel = 'all' | 'mentions' | 'none';
export type ChatMessageKind = 'user' | 'system';
/** Broadcast mentions: the whole channel or the people online. */
export type ChatSpecialMention = 'channel' | 'here';

/** The signed-in user's relation to a conversation. */
export interface ChatMembership {
  readonly role: ChatRole;
  readonly notifyLevel: ChatNotifyLevel;
  readonly mutedUntil: string | null;
  readonly lastReadSeq: number;
  readonly joinedAt: string;
}

export interface ChatConversation {
  readonly id: string;
  readonly organizationId: string;
  readonly kind: ChatConversationKind;
  readonly name: string;
  readonly topic: string;
  readonly visibility: ChatVisibility;
  readonly teamId: string | null;
  readonly projectId: string | null;
  /** Seq of the newest message. */
  readonly lastSeq: number;
  /** Messages newer than the read marker of the signed-in user. */
  readonly unreadCount: number;
  readonly archivedAt: string | null;
  readonly createdAt: string;
  readonly updatedAt: string;
  readonly membership: ChatMembership;
}

/** A conversation of the list, with the mentions that are still unread. */
export interface ChatConversationListItem extends ChatConversation {
  readonly mentionCount: number;
}

/** A public channel of the organization that the user may join. */
export interface ChatPublicChannel {
  readonly id: string;
  readonly organizationId: string;
  readonly name: string;
  readonly topic: string;
  readonly createdAt: string;
}

export interface ChatMember {
  readonly userId: string;
  readonly name: string;
  readonly role: ChatRole;
  readonly joinedAt: string;
}

export interface ChatMessageAuthor {
  readonly id: string;
  readonly name: string;
}

export interface ChatMessageMention {
  readonly userId: string | null;
  readonly special: ChatSpecialMention | null;
}

export interface ChatReaction {
  readonly emoji: string;
  readonly count: number;
  readonly me: boolean;
}

/** A message. When deleted, `body` is null and `deleted` is true. */
export interface ChatMessage {
  readonly id: string;
  readonly conversationId: string;
  readonly seq: number;
  readonly author: ChatMessageAuthor;
  readonly kind: ChatMessageKind;
  readonly body: string | null;
  readonly deleted: boolean;
  readonly parentId: string | null;
  readonly threadReplyCount: number;
  readonly version: number;
  readonly editedAt: string | null;
  readonly createdAt: string;
  readonly mentions: readonly ChatMessageMention[];
  readonly reactions: readonly ChatReaction[];
}

/** One page of a list. `nextCursor` is set only on the conversation list. */
export interface ChatPage<T> {
  readonly items: readonly T[];
  readonly nextCursor: string | null;
  readonly limit: number;
}

export interface ChatMessageQuery {
  /** Older messages: the page ends before this seq. */
  readonly beforeSeq?: number;
  /** Newer messages: the page starts after this seq. */
  readonly afterSeq?: number;
  readonly limit?: number;
}

export interface ChatDirectInput {
  readonly organizationId: string;
  readonly userId: string;
}

export interface ChatGroupInput {
  readonly organizationId: string;
  readonly name: string;
  readonly memberIds: readonly string[];
}

export interface ChatChannelInput {
  readonly organizationId: string;
  readonly name: string;
  readonly topic: string;
  readonly visibility: ChatVisibility;
}

export interface ChatSendInput {
  readonly body: string;
}

/**
 * A live event from `GET /chat/stream`. The server sends identifiers only, so the client
 * reloads what it shows. Fields absent from the event are null.
 */
export interface ChatEvent {
  /** Event name, for example `chat.message.created`. */
  readonly type: string;
  readonly conversationId: string | null;
  readonly messageId: string | null;
  readonly userId: string | null;
  readonly seq: number | null;
}
