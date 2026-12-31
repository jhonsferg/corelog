import { Injectable, OnDestroy, computed, effect, inject, signal, untracked } from '@angular/core';
import { Observable, Subscription, firstValueFrom } from 'rxjs';
import {
  AuthStore,
  ChatApiService,
  type ChatConversation,
  type ChatConversationListItem,
  type ChatEvent,
  type ChatMessage,
  type ChatVisibility,
  ChatStream,
  LanguageService,
  NotificationService,
} from '@corelog/core';

import { conversationTitle, mergeMessages } from './chat-format';

/** Conversations loaded per list request. */
export const CONVERSATION_PAGE_SIZE = 100;
/** Messages loaded per request, for the newest page and for each older page. */
export const MESSAGE_PAGE_SIZE = 50;
/** The newest messages re-read when the open conversation changes. */
export const MESSAGE_REFRESH_SIZE = 100;
/** Live events arrive in bursts; the list is reloaded once per burst. */
export const LIST_REFRESH_DELAY_MS = 300;

export type ChatMessagesStatus = 'idle' | 'loading' | 'ready' | 'failed';

/** An unsent body and its Idempotency-Key, kept so a retry does not deliver twice. */
interface PendingSend {
  readonly conversationId: string;
  readonly body: string;
  readonly key: string;
}

/**
 * State of the chat screen for the active organization. The page provides one instance, so it
 * lives while the screen does. Every response is checked against the generation it was asked
 * in: when the organization changes, answers that arrive late are dropped and nothing of the
 * previous organization stays on screen.
 */
@Injectable()
export class ChatStore implements OnDestroy {
  private readonly api = inject(ChatApiService);
  private readonly stream = inject(ChatStream);
  private readonly notify = inject(NotificationService);
  private readonly auth = inject(AuthStore);
  private readonly language = inject(LanguageService).language;

  /** Organization the state belongs to. Null while none is selected. */
  private orgId: string | null = null;
  /** Bumped on every organization switch and on destroy. */
  private generation = 0;
  private refreshTimer: ReturnType<typeof setTimeout> | null = null;
  private pendingSend: PendingSend | null = null;
  /** Newest seq sent as read per conversation, so repeated reads are not sent. */
  private readonly readMarks = new Map<string, number>();
  private readonly streamEvents: Subscription;

  private readonly conversationsState = signal<ChatConversationListItem[] | null>(null);
  private readonly listFailedState = signal(false);
  private readonly nextCursorState = signal<string | null>(null);
  private readonly loadingMoreState = signal(false);
  private readonly selectedIdState = signal<string | null>(null);
  private readonly messagesState = signal<ChatMessage[]>([]);
  private readonly messagesStatusState = signal<ChatMessagesStatus>('idle');
  private readonly hasOlderState = signal(false);
  private readonly loadingOlderState = signal(false);
  private readonly sendingState = signal(false);
  /** Name of the other person of each direct conversation. Empty when it could not be read. */
  private readonly partnerNamesState = signal<Readonly<Record<string, string>>>({});

  /** Conversations of the active organization; null until the first load answers. */
  readonly conversations = this.conversationsState.asReadonly();
  readonly listFailed = this.listFailedState.asReadonly();
  readonly hasMoreConversations = computed(() => this.nextCursorState() !== null);
  readonly loadingMore = this.loadingMoreState.asReadonly();
  readonly selectedId = this.selectedIdState.asReadonly();
  readonly selected = computed<ChatConversationListItem | null>(() => {
    const id = this.selectedIdState();
    return this.conversationsState()?.find((conversation) => conversation.id === id) ?? null;
  });
  readonly messages = this.messagesState.asReadonly();
  readonly messagesStatus = this.messagesStatusState.asReadonly();
  readonly hasOlder = this.hasOlderState.asReadonly();
  readonly loadingOlder = this.loadingOlderState.asReadonly();
  readonly sending = this.sendingState.asReadonly();
  readonly currentUserId = computed(() => this.auth.user()?.id ?? null);
  /** True while the live stream is open. */
  readonly live = this.stream.connected;

  constructor() {
    this.streamEvents = this.stream.events.subscribe((event) => this.onEvent(event));
    this.stream.start();
    // Each time the stream opens, events may have been missed: reload what is shown.
    effect(() => {
      if (this.stream.connected()) {
        untracked(() => this.resync());
      }
    });
  }

  ngOnDestroy(): void {
    this.generation += 1;
    this.clearRefreshTimer();
    this.streamEvents.unsubscribe();
    this.stream.stop();
  }

  /** Display name of a conversation: a direct message shows the other person. */
  titleOf(conversation: ChatConversation): string {
    const partner = this.partnerNamesState()[conversation.id] || null;
    return conversationTitle(conversation, partner, this.language());
  }

  /**
   * Called by the page whenever the active organization is known or changes. Everything shown
   * belongs to the previous organization and is dropped; the list is then loaded again.
   */
  switchOrganization(organizationId: string | null): void {
    if (organizationId === this.orgId) {
      return;
    }
    this.orgId = organizationId;
    this.generation += 1;
    this.clearRefreshTimer();
    this.readMarks.clear();
    this.pendingSend = null;
    this.conversationsState.set(null);
    this.listFailedState.set(false);
    this.nextCursorState.set(null);
    this.loadingMoreState.set(false);
    this.selectedIdState.set(null);
    this.messagesState.set([]);
    this.messagesStatusState.set('idle');
    this.hasOlderState.set(false);
    this.loadingOlderState.set(false);
    this.sendingState.set(false);
    this.partnerNamesState.set({});
    if (organizationId !== null) {
      void this.loadConversations();
    }
  }

  /** Loads the first page of conversations. A failure shows the error state only when nothing is loaded. */
  async loadConversations(): Promise<void> {
    const organizationId = this.orgId;
    if (organizationId === null) return;
    const generation = this.generation;
    try {
      const page = await firstValueFrom(
        this.api.listConversations(organizationId, { limit: CONVERSATION_PAGE_SIZE }),
      );
      if (generation !== this.generation) return;
      this.listFailedState.set(false);
      this.conversationsState.set([...page.items]);
      this.nextCursorState.set(page.nextCursor);
      if (this.selectedIdState() !== null && !this.isSelectionListed()) {
        this.selectedIdState.set(null);
        this.messagesState.set([]);
        this.messagesStatusState.set('idle');
      }
      void this.resolvePartnerNames(page.items, generation);
    } catch {
      if (generation !== this.generation) return;
      if (this.conversationsState() === null) {
        this.listFailedState.set(true);
      }
    }
  }

  /** Appends the next page of conversations. */
  async loadMoreConversations(): Promise<void> {
    const organizationId = this.orgId;
    const cursor = this.nextCursorState();
    if (organizationId === null || cursor === null || this.loadingMoreState()) return;
    const generation = this.generation;
    this.loadingMoreState.set(true);
    try {
      const page = await firstValueFrom(
        this.api.listConversations(organizationId, { cursor, limit: CONVERSATION_PAGE_SIZE }),
      );
      if (generation !== this.generation) return;
      const known = new Set((this.conversationsState() ?? []).map((item) => item.id));
      const fresh = page.items.filter((item) => !known.has(item.id));
      this.conversationsState.update((current) => [...(current ?? []), ...fresh]);
      this.nextCursorState.set(page.nextCursor);
      void this.resolvePartnerNames(page.items, generation);
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
    } finally {
      if (generation === this.generation) this.loadingMoreState.set(false);
    }
  }

  /** Opens a conversation: its newest messages load, and it is marked as read. */
  select(conversationId: string | null): void {
    if (conversationId === this.selectedIdState()) return;
    this.selectedIdState.set(conversationId);
    this.messagesState.set([]);
    this.hasOlderState.set(false);
    this.loadingOlderState.set(false);
    this.pendingSend = null;
    if (conversationId === null) {
      this.messagesStatusState.set('idle');
      return;
    }
    this.messagesStatusState.set('loading');
    void this.loadLatest(conversationId);
  }

  /** Reads the open conversation again after its messages failed to load. */
  retryMessages(): void {
    const conversationId = this.selectedIdState();
    if (conversationId === null) return;
    this.messagesStatusState.set('loading');
    void this.loadLatest(conversationId);
  }

  /** Loads the page of messages older than the oldest one shown. */
  async loadOlder(): Promise<void> {
    const conversationId = this.selectedIdState();
    const oldest = this.messagesState()[0];
    if (conversationId === null || !oldest || !this.hasOlderState() || this.loadingOlderState()) {
      return;
    }
    const generation = this.generation;
    this.loadingOlderState.set(true);
    try {
      const page = await firstValueFrom(
        this.api.listMessages(conversationId, { beforeSeq: oldest.seq, limit: MESSAGE_PAGE_SIZE }),
      );
      if (generation !== this.generation || this.selectedIdState() !== conversationId) return;
      this.messagesState.update((current) => mergeMessages(current, page.items));
      this.hasOlderState.set(page.items.length === MESSAGE_PAGE_SIZE);
    } catch (error) {
      if (generation === this.generation && this.selectedIdState() === conversationId) {
        this.notify.error(error);
      }
    } finally {
      if (generation === this.generation) this.loadingOlderState.set(false);
    }
  }

  /**
   * Sends a message to the open conversation. A retry of the same body reuses its key, so the
   * server stores it once. Resolves true when the message was stored.
   */
  async send(body: string): Promise<boolean> {
    const conversationId = this.selectedIdState();
    const text = body.trim();
    if (conversationId === null || text === '' || this.sendingState()) return false;
    const previous = this.pendingSend;
    const key =
      previous && previous.conversationId === conversationId && previous.body === text
        ? previous.key
        : crypto.randomUUID();
    this.pendingSend = { conversationId, body: text, key };
    const generation = this.generation;
    this.sendingState.set(true);
    try {
      const message = await firstValueFrom(
        this.api.sendMessage(conversationId, { body: text }, key),
      );
      if (generation !== this.generation) return false;
      this.pendingSend = null;
      if (this.selectedIdState() === conversationId) {
        this.messagesState.update((current) => mergeMessages(current, [message]));
        this.markRead(conversationId, message.seq);
      }
      this.scheduleListRefresh();
      return true;
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
      return false;
    } finally {
      if (generation === this.generation) this.sendingState.set(false);
    }
  }

  /** Changes the body of an own message. Resolves true when the server kept the change. */
  async edit(messageId: string, body: string): Promise<boolean> {
    const conversationId = this.selectedIdState();
    const text = body.trim();
    if (conversationId === null || text === '') return false;
    const generation = this.generation;
    try {
      const message = await firstValueFrom(this.api.editMessage(conversationId, messageId, text));
      if (generation !== this.generation) return false;
      if (this.selectedIdState() === conversationId) {
        this.messagesState.update((current) => mergeMessages(current, [message]));
      }
      return true;
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
      return false;
    }
  }

  /** Deletes an own message. The message stays in the list, marked as deleted. */
  async remove(messageId: string): Promise<boolean> {
    const conversationId = this.selectedIdState();
    if (conversationId === null) return false;
    const generation = this.generation;
    try {
      await firstValueFrom(this.api.deleteMessage(conversationId, messageId));
      if (generation !== this.generation) return false;
      await this.refreshMessages(conversationId);
      return true;
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
      return false;
    }
  }

  /** Joins a public channel and opens it. */
  async join(conversationId: string): Promise<boolean> {
    const generation = this.generation;
    try {
      await firstValueFrom(this.api.join(conversationId));
      if (generation !== this.generation) return false;
      await this.loadConversations();
      if (generation !== this.generation) return false;
      this.select(conversationId);
      return true;
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
      return false;
    }
  }

  /** Opens the direct conversation with a member, creating it when it does not exist yet. */
  async openDirect(userId: string): Promise<boolean> {
    return this.create((organizationId) => this.api.createDirect({ organizationId, userId }));
  }

  async createGroup(name: string, memberIds: readonly string[]): Promise<boolean> {
    return this.create((organizationId) =>
      this.api.createGroup({ organizationId, name: name.trim(), memberIds }),
    );
  }

  async createChannel(name: string, topic: string, visibility: ChatVisibility): Promise<boolean> {
    return this.create((organizationId) =>
      this.api.createChannel({
        organizationId,
        name: name.trim(),
        topic: topic.trim(),
        visibility,
      }),
    );
  }

  /** Runs a creation in the active organization, then shows the new conversation. */
  private async create(
    request: (organizationId: string) => Observable<ChatConversation>,
  ): Promise<boolean> {
    const organizationId = this.orgId;
    if (organizationId === null) return false;
    const generation = this.generation;
    try {
      const conversation = await firstValueFrom(request(organizationId));
      if (generation !== this.generation) return false;
      await this.loadConversations();
      if (generation !== this.generation) return false;
      if (!this.isListed(conversation.id)) {
        this.conversationsState.update((current) => [
          { ...conversation, mentionCount: 0 },
          ...(current ?? []),
        ]);
      }
      this.select(conversation.id);
      return true;
    } catch (error) {
      if (generation === this.generation) this.notify.error(error);
      return false;
    }
  }

  private async loadLatest(conversationId: string): Promise<void> {
    const generation = this.generation;
    try {
      const page = await firstValueFrom(
        this.api.listMessages(conversationId, { limit: MESSAGE_PAGE_SIZE }),
      );
      if (generation !== this.generation || this.selectedIdState() !== conversationId) return;
      this.messagesState.set(mergeMessages([], page.items));
      this.hasOlderState.set(page.items.length === MESSAGE_PAGE_SIZE);
      this.messagesStatusState.set('ready');
      this.markRead(conversationId, this.newestSeq());
    } catch {
      if (generation === this.generation && this.selectedIdState() === conversationId) {
        this.messagesStatusState.set('failed');
      }
    }
  }

  /** Re-reads the newest messages and merges them, so new, edited and deleted ones show. */
  private async refreshMessages(conversationId: string): Promise<void> {
    const generation = this.generation;
    try {
      const page = await firstValueFrom(
        this.api.listMessages(conversationId, { limit: MESSAGE_REFRESH_SIZE }),
      );
      if (generation !== this.generation || this.selectedIdState() !== conversationId) return;
      this.messagesState.update((current) => mergeMessages(current, page.items));
      this.markRead(conversationId, this.newestSeq());
    } catch {
      // The next event or reconnection reads the messages again.
    }
  }

  /** Moves the read marker forward. Failures are retried by the next read. */
  private markRead(conversationId: string, seq: number): void {
    const organizationId = this.orgId;
    const known = this.readMarks.get(conversationId) ?? this.listedLastRead(conversationId);
    if (organizationId === null || seq <= known) return;
    this.readMarks.set(conversationId, seq);
    const generation = this.generation;
    void firstValueFrom(this.api.markRead(conversationId, seq))
      .then(() => {
        if (generation === this.generation) this.scheduleListRefresh();
      })
      .catch(() => {
        if (generation === this.generation) this.readMarks.delete(conversationId);
      });
  }

  private onEvent(event: ChatEvent): void {
    if (this.orgId === null) return;
    const selected = this.selectedIdState();
    const me = this.currentUserId();
    if (
      event.type === 'chat.member.removed' &&
      event.userId !== null &&
      event.userId === me &&
      event.conversationId === selected
    ) {
      this.select(null);
    }
    if (
      selected !== null &&
      event.conversationId === selected &&
      (event.type.startsWith('chat.message.') || event.type === 'chat.reaction.changed')
    ) {
      void this.refreshMessages(selected);
    }
    this.scheduleListRefresh();
  }

  /** Reloads the list and the open conversation after a reconnection. */
  private resync(): void {
    this.scheduleListRefresh();
    const selected = this.selectedIdState();
    if (selected !== null) {
      void this.refreshMessages(selected);
    }
  }

  private scheduleListRefresh(): void {
    // A pending reload already reads the latest state, so the burst shares one request.
    if (this.refreshTimer !== null) return;
    this.refreshTimer = setTimeout(() => {
      this.refreshTimer = null;
      void this.loadConversations();
    }, LIST_REFRESH_DELAY_MS);
  }

  private clearRefreshTimer(): void {
    if (this.refreshTimer !== null) {
      clearTimeout(this.refreshTimer);
      this.refreshTimer = null;
    }
  }

  /** Reads the other person of each direct conversation that has no name yet. */
  private async resolvePartnerNames(
    items: readonly ChatConversationListItem[],
    generation: number,
  ): Promise<void> {
    const known = this.partnerNamesState();
    const me = this.currentUserId();
    for (const item of items) {
      if (item.kind !== 'dm' || item.id in known) continue;
      try {
        const members = await firstValueFrom(this.api.listMembers(item.id));
        if (generation !== this.generation) return;
        const partner = members.find((member) => member.userId !== me);
        this.partnerNamesState.update((current) => ({
          ...current,
          [item.id]: partner?.name ?? '',
        }));
      } catch {
        if (generation !== this.generation) return;
        this.partnerNamesState.update((current) => ({ ...current, [item.id]: '' }));
      }
    }
  }

  private isListed(conversationId: string): boolean {
    return (this.conversationsState() ?? []).some((item) => item.id === conversationId);
  }

  private isSelectionListed(): boolean {
    return this.isListed(this.selectedIdState() ?? '');
  }

  private listedLastRead(conversationId: string): number {
    const item = (this.conversationsState() ?? []).find((c) => c.id === conversationId);
    return item?.membership.lastReadSeq ?? 0;
  }

  private newestSeq(): number {
    const messages = this.messagesState();
    return messages.length === 0 ? 0 : messages[messages.length - 1].seq;
  }
}
