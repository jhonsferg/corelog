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
import type { ChatMessage } from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Button } from 'primeng/button';
import { Textarea } from 'primeng/textarea';

import { ChatComposer, MESSAGE_MAX_LENGTH } from '../chat-composer/chat-composer';
import { CHAT_KIND_LABELS, buildTimeline, timeLabel } from '../chat-format';
import { ChatStore } from '../chat-store';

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
  protected readonly kindLabels = CHAT_KIND_LABELS;
  protected readonly timeLabel = timeLabel;
  protected readonly maxLength = MESSAGE_MAX_LENGTH;

  protected readonly timeline = computed(() => buildTimeline(this.store.messages(), new Date()));
  protected readonly editingId = signal<string | null>(null);
  protected readonly editDraft = signal('');
  protected readonly editSaving = signal(false);
  protected readonly deleting = signal<ChatMessage | null>(null);
  protected readonly deleteBusy = signal(false);
  /** The scrolling list of messages, present while a conversation is open. */
  private readonly bodyRef = viewChild<ElementRef<HTMLElement>>('body');

  /** Whether the view follows new messages (the user has not scrolled up). */
  private pinned = true;

  constructor() {
    // New messages scroll into view only when the user is already at the end.
    effect(() => {
      this.store.messages();
      untracked(() =>
        afterNextRender(() => this.followEnd(), { injector: this.injector }),
      );
    });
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

  private followEnd(): void {
    const list = this.bodyRef()?.nativeElement;
    if (list && this.pinned) {
      list.scrollTop = list.scrollHeight;
    }
  }
}
