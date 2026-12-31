import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  LanguageService,
  injectMessages,
  type ChatConversationKind,
  type ChatMessage,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';

import { ChatComposer, MESSAGE_MAX_LENGTH } from '../chat-composer/chat-composer';
import { arrivedAfter, buildTimeline, chatKindLabel, timeLabel } from '../chat-format';
import { ChatStore } from '../chat-store';
import { CHAT_VIEW_MESSAGES } from './chat-conversation-view.messages';

/** A scroll within this distance of the end keeps the view pinned to the newest message. */
const PIN_THRESHOLD_PX = 80;

/** The open conversation: its messages, the edit and delete of own messages, and the composer. */
@Component({
  selector: 'app-chat-conversation-view',
  imports: [
    Button,
    ChatComposer,
    ConfirmModal,
    EmptyState,
    ErrorState,
    FormsModule,
    LoadingSkeleton,
    Textarea,
  ],
  templateUrl: './chat-conversation-view.html',
  styleUrl: './chat-conversation-view.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatConversationView {
  protected readonly store = inject(ChatStore);
  private readonly injector = inject(Injector);
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(CHAT_VIEW_MESSAGES);
  protected readonly maxLength = MESSAGE_MAX_LENGTH;

  protected readonly timeline = computed(() =>
    buildTimeline(this.store.messages(), new Date(), this.language()),
  );
  protected readonly editingId = signal<string | null>(null);
  protected readonly editDraft = signal('');
  protected readonly editSaving = signal(false);
  protected readonly deleting = signal<ChatMessage | null>(null);
  protected readonly deleteBusy = signal(false);
  /** The scrolling list of messages, present while a conversation is open. */
  private readonly bodyRef = viewChild<ElementRef<HTMLElement>>('body');

  /** Messages that arrived while scrolled up; the "Mensajes nuevos" button shows them. */
  protected readonly unseen = signal(0);

  /** Whether the view follows new messages (the user has not scrolled up). */
  private pinned = true;
  /** Conversation and newest seq handled by the last run of the effect. */
  private shownConversationId: string | null = null;
  private shownNewestSeq = 0;

  constructor() {
    effect(() => {
      const conversationId = this.store.selectedId();
      const messages = this.store.messages();
      untracked(() => this.onMessagesChanged(conversationId, messages));
    });
  }

  protected kindLabel(kind: ChatConversationKind): string {
    return chatKindLabel(kind, this.language());
  }

  protected timeLabel(iso: string): string {
    return timeLabel(iso, this.language());
  }

  protected isOwn(message: ChatMessage): boolean {
    return message.kind === 'user' && message.author.id === this.store.currentUserId();
  }

  protected canEdit(message: ChatMessage): boolean {
    return !message.deleted && this.isOwn(message);
  }

  /** Own messages, and any message for the owner of a group or channel. */
  protected canDelete(message: ChatMessage): boolean {
    if (message.deleted || message.kind !== 'user') return false;
    if (this.isOwn(message)) return true;
    const conversation = this.store.selected();
    return (
      conversation !== null &&
      conversation.kind !== 'dm' &&
      conversation.membership.role === 'owner'
    );
  }

  protected onScroll(event: Event): void {
    const element = event.target as HTMLElement;
    this.pinned =
      element.scrollHeight - element.scrollTop - element.clientHeight < PIN_THRESHOLD_PX;
    if (this.pinned) {
      this.unseen.set(0);
    }
  }

  /** Scrolls to the newest message and hides the "Mensajes nuevos" button. */
  protected jumpToNewest(): void {
    this.pinned = true;
    this.unseen.set(0);
    this.followEnd();
  }

  protected startEdit(message: ChatMessage): void {
    this.editingId.set(message.id);
    this.editDraft.set(message.body ?? '');
  }

  protected cancelEdit(): void {
    this.editingId.set(null);
    this.editDraft.set('');
  }

  protected async saveEdit(message: ChatMessage): Promise<void> {
    if (this.editSaving() || this.editDraft().trim() === '') return;
    this.editSaving.set(true);
    const saved = await this.store.edit(message.id, this.editDraft());
    this.editSaving.set(false);
    if (saved) {
      this.cancelEdit();
    }
  }

  protected askDelete(message: ChatMessage): void {
    this.deleting.set(message);
  }

  protected async confirmDelete(): Promise<void> {
    const message = this.deleting();
    if (message === null || this.deleteBusy()) return;
    this.deleteBusy.set(true);
    const removed = await this.store.remove(message.id);
    this.deleteBusy.set(false);
    if (removed) {
      this.deleting.set(null);
    }
  }

  /**
   * Follows the newest message: a new message scrolls into view when the user is at the end or
   * wrote it; otherwise it only counts towards the "Mensajes nuevos" button.
   */
  private onMessagesChanged(conversationId: string | null, messages: readonly ChatMessage[]): void {
    if (conversationId !== this.shownConversationId) {
      // Another conversation opens at its newest message.
      this.shownConversationId = conversationId;
      this.shownNewestSeq = 0;
      this.pinned = true;
      this.unseen.set(0);
    }
    const newestSeq = messages.length === 0 ? 0 : messages[messages.length - 1].seq;
    if (newestSeq <= this.shownNewestSeq) return;
    const arrived = arrivedAfter(messages, this.shownNewestSeq);
    this.shownNewestSeq = newestSeq;
    if (this.pinned || arrived.some((message) => this.isOwn(message))) {
      this.pinned = true;
      this.unseen.set(0);
      afterNextRender(() => this.followEnd(), { injector: this.injector });
    } else {
      this.unseen.update((count) => count + arrived.length);
    }
  }

  private followEnd(): void {
    const list = this.bodyRef()?.nativeElement;
    if (list && this.pinned) {
      list.scrollTop = list.scrollHeight;
    }
  }
}
