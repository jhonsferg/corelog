import { ChangeDetectionStrategy, Component, inject, output } from '@angular/core';
import { LanguageService, injectMessages, type ChatConversationKind } from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Button } from 'primeng/button';

import { chatKindLabel, unreadLabel } from '../chat-format';
import { CHAT_LIST_MESSAGES } from './chat-conversation-list.messages';
import { ChatStore } from '../chat-store';

/** Conversations of the active organization, with their unread counts. */
@Component({
  selector: 'app-chat-conversation-list',
  imports: [Button, EmptyState, ErrorState, LoadingSkeleton],
  templateUrl: './chat-conversation-list.html',
  styleUrl: './chat-conversation-list.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatConversationList {
  protected readonly store = inject(ChatStore);
  protected readonly t = injectMessages(CHAT_LIST_MESSAGES);
  private readonly language = inject(LanguageService).language;
  protected readonly unreadLabel = unreadLabel;
  /** Asks the page to open the new-conversation dialog (from the empty state). */
  readonly newConversation = output<void>();
  /** Asks the page to open the public channels dialog (from the empty state). */
  readonly browseChannels = output<void>();

  protected kindLabel(kind: ChatConversationKind): string {
    return chatKindLabel(kind, this.language());
  }
}
