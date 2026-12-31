import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import type {
  ChatChannelInput,
  ChatConversation,
  ChatConversationKind,
  ChatConversationListItem,
  ChatDirectInput,
  ChatGroupInput,
  ChatMember,
  ChatMembership,
  ChatMessage,
  ChatMessageKind,
  ChatMessageMention,
  ChatMessageQuery,
  ChatNotifyLevel,
  ChatPage,
  ChatPublicChannel,
  ChatReaction,
  ChatRole,
  ChatSendInput,
  ChatSpecialMention,
  ChatVisibility,
} from '../../models/chat.model';

interface MembershipDto {
  role: ChatRole;
  notify_level: ChatNotifyLevel;
  muted_until: string | null;
  last_read_seq: number;
  joined_at: string;
}

interface ConversationDto {
  id: string;
  organization_id: string;
  kind: ChatConversationKind;
  name: string;
  topic: string;
  visibility: ChatVisibility;
  team_id: string | null;
  project_id: string | null;
  last_seq: number;
  unread_count: number;
  archived_at: string | null;
  created_at: string;
  updated_at: string;
  membership: MembershipDto;
}

interface ListItemDto extends ConversationDto {
  mention_count: number;
}

interface PublicChannelDto {
  id: string;
  organization_id: string;
  name: string;
  topic: string;
  created_at: string;
}

interface MemberDto {
  user_id: string;
  name: string;
  role: ChatRole;
  joined_at: string;
}

interface MentionDto {
  user_id: string | null;
  special: ChatSpecialMention | null;
}

interface ReactionDto {
  emoji: string;
  count: number;
  me: boolean;
}

interface MessageDto {
  id: string;
  conversation_id: string;
  seq: number;
  author: { id: string; name: string };
  kind: ChatMessageKind;
  body: string | null;
  deleted: boolean;
  parent_id: string | null;
  thread_reply_count: number;
  version: number;
  edited_at: string | null;
  created_at: string;
  mentions: MentionDto[] | null;
  reactions: ReactionDto[] | null;
}

interface PageDto<T> {
  items: T[] | null;
  meta: { next_cursor: string | null; limit: number };
}

function toMembership(dto: MembershipDto): ChatMembership {
  return {
    role: dto.role,
    notifyLevel: dto.notify_level,
    mutedUntil: dto.muted_until ?? null,
    lastReadSeq: dto.last_read_seq,
    joinedAt: dto.joined_at,
  };
}

function toConversation(dto: ConversationDto): ChatConversation {
  return {
    id: dto.id,
    organizationId: dto.organization_id,
    kind: dto.kind,
    name: dto.name,
    topic: dto.topic,
    visibility: dto.visibility,
    teamId: dto.team_id ?? null,
    projectId: dto.project_id ?? null,
    lastSeq: dto.last_seq,
    unreadCount: dto.unread_count,
    archivedAt: dto.archived_at ?? null,
    createdAt: dto.created_at,
    updatedAt: dto.updated_at,
    membership: toMembership(dto.membership),
  };
}

function toListItem(dto: ListItemDto): ChatConversationListItem {
  return { ...toConversation(dto), mentionCount: dto.mention_count };
}

function toPublicChannel(dto: PublicChannelDto): ChatPublicChannel {
  return {
    id: dto.id,
    organizationId: dto.organization_id,
    name: dto.name,
    topic: dto.topic,
    createdAt: dto.created_at,
  };
}

function toMember(dto: MemberDto): ChatMember {
  return { userId: dto.user_id, name: dto.name, role: dto.role, joinedAt: dto.joined_at };
}

function toMention(dto: MentionDto): ChatMessageMention {
  return { userId: dto.user_id ?? null, special: dto.special ?? null };
}

function toMessage(dto: MessageDto): ChatMessage {
  return {
    id: dto.id,
    conversationId: dto.conversation_id,
    seq: dto.seq,
    author: { id: dto.author.id, name: dto.author.name },
    kind: dto.kind,
    body: dto.body,
    deleted: dto.deleted,
    parentId: dto.parent_id ?? null,
    threadReplyCount: dto.thread_reply_count,
    version: dto.version,
    editedAt: dto.edited_at ?? null,
    createdAt: dto.created_at,
    mentions: (dto.mentions ?? []).map(toMention),
    reactions: (dto.reactions ?? []).map(
      (reaction): ChatReaction => ({
        emoji: reaction.emoji,
        count: reaction.count,
        me: reaction.me,
      }),
    ),
  };
}

function toPage<D, T>(data: PageDto<D>, convert: (dto: D) => T): ChatPage<T> {
  return {
    items: (data.items ?? []).map(convert),
    nextCursor: data.meta.next_cursor ?? null,
    limit: data.meta.limit,
  };
}

/** Keeps only the parameters that have a value, so absent filters are not sent. */
function toParams(values: Readonly<Record<string, string | number | undefined>>): HttpParams {
  let params = new HttpParams();
  for (const [name, value] of Object.entries(values)) {
    if (value !== undefined) {
      params = params.set(name, String(value));
    }
  }
  return params;
}

/**
 * Chat of an organization (see docs/chat.md). Every call that lists or creates names the
 * organization explicitly, so a stale selection can never read another organization's data.
 */
@Injectable({ providedIn: 'root' })
export class ChatApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = `${inject(API_URL)}/chat`;

  /** Conversations of the caller in the organization, with unread counts. Pages follow nextCursor. */
  listConversations(
    organizationId: string,
    options: { readonly cursor?: string; readonly limit?: number } = {},
  ): Observable<ChatPage<ChatConversationListItem>> {
    const params = toParams({
      organization_id: organizationId,
      cursor: options.cursor,
      limit: options.limit,
    });
    return this.http
      .get<{ data: PageDto<ListItemDto> }>(`${this.baseUrl}/conversations`, { params })
      .pipe(map((response) => toPage(response.data, toListItem)));
  }

  /** Public channels of the organization that the caller may join. */
  listPublicChannels(
    organizationId: string,
    options: { readonly query?: string; readonly limit?: number } = {},
  ): Observable<ChatPage<ChatPublicChannel>> {
    const params = toParams({
      organization_id: organizationId,
      q: options.query,
      limit: options.limit,
    });
    return this.http
      .get<{ data: PageDto<PublicChannelDto> }>(`${this.baseUrl}/conversations/public`, { params })
      .pipe(map((response) => toPage(response.data, toPublicChannel)));
  }

  getConversation(id: string): Observable<ChatConversation> {
    return this.http
      .get<{ data: ConversationDto }>(this.conversation(id))
      .pipe(map((response) => toConversation(response.data)));
  }

  /** Opens the direct conversation with a member. The server returns the existing one when there is one. */
  createDirect(input: ChatDirectInput): Observable<ChatConversation> {
    return this.http
      .post<{ data: ConversationDto }>(`${this.baseUrl}/conversations/direct`, {
        organization_id: input.organizationId,
        user_id: input.userId,
      })
      .pipe(map((response) => toConversation(response.data)));
  }

  createGroup(input: ChatGroupInput): Observable<ChatConversation> {
    return this.http
      .post<{ data: ConversationDto }>(`${this.baseUrl}/conversations/groups`, {
        organization_id: input.organizationId,
        name: input.name,
        member_ids: [...input.memberIds],
      })
      .pipe(map((response) => toConversation(response.data)));
  }

  createChannel(input: ChatChannelInput): Observable<ChatConversation> {
    return this.http
      .post<{ data: ConversationDto }>(`${this.baseUrl}/conversations/channels`, {
        organization_id: input.organizationId,
        name: input.name,
        topic: input.topic,
        visibility: input.visibility,
      })
      .pipe(map((response) => toConversation(response.data)));
  }

  /** Joins a public channel. Private conversations answer 404. */
  join(id: string): Observable<ChatConversation> {
    return this.http
      .post<{ data: ConversationDto }>(`${this.conversation(id)}/join`, {})
      .pipe(map((response) => toConversation(response.data)));
  }

  listMembers(id: string): Observable<ChatMember[]> {
    return this.http
      .get<{ data: MemberDto[] }>(`${this.conversation(id)}/members`)
      .pipe(map((response) => response.data.map(toMember)));
  }

  /**
   * One page of messages in ascending seq order. Without a query it is the newest page; beforeSeq
   * loads older messages and afterSeq newer ones.
   */
  listMessages(id: string, query: ChatMessageQuery = {}): Observable<ChatPage<ChatMessage>> {
    const params = toParams({
      before_seq: query.beforeSeq,
      after_seq: query.afterSeq,
      limit: query.limit,
    });
    return this.http
      .get<{ data: PageDto<MessageDto> }>(`${this.conversation(id)}/messages`, { params })
      .pipe(map((response) => toPage(response.data, toMessage)));
  }

  /**
   * Sends a message. The same Idempotency-Key repeats a request safely: the stored message comes
   * back. The caller keeps one key per message it is trying to deliver.
   */
  sendMessage(id: string, input: ChatSendInput, idempotencyKey: string): Observable<ChatMessage> {
    return this.http
      .post<{ data: MessageDto }>(
        `${this.conversation(id)}/messages`,
        { body: input.body },
        { headers: { 'Idempotency-Key': idempotencyKey } },
      )
      .pipe(map((response) => toMessage(response.data)));
  }

  /** Edits the body of an own message. */
  editMessage(id: string, messageId: string, body: string): Observable<ChatMessage> {
    return this.http
      .patch<{ data: MessageDto }>(this.message(id, messageId), { body })
      .pipe(map((response) => toMessage(response.data)));
  }

  /** Deletes a message (soft delete). Allowed for the author. */
  deleteMessage(id: string, messageId: string): Observable<void> {
    return this.http.delete<void>(this.message(id, messageId));
  }

  /** Moves the read marker of the caller. It never moves back. */
  markRead(id: string, seq: number): Observable<void> {
    return this.http.put<void>(`${this.conversation(id)}/read`, { seq });
  }

  private conversation(id: string): string {
    return `${this.baseUrl}/conversations/${encodeURIComponent(id)}`;
  }

  private message(id: string, messageId: string): string {
    return `${this.conversation(id)}/messages/${encodeURIComponent(messageId)}`;
  }
}
