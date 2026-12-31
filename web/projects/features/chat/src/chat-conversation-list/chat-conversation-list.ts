import { ChangeDetectionStrategy, Component, inject, output } from '@angular/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Button } from 'primeng/button';

import { CHAT_KIND_LABELS, unreadLabel } from '../chat-format';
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
  protected readonly kindLabels = CHAT_KIND_LABELS;
  protected readonly unreadLabel = unreadLabel;
  /** Asks the page to open the new-conversation dialog (from the empty state). */
  readonly newConversation = output<void>();
  /** Asks the page to open the public channels dialog (from the empty state). */
  readonly browseChannels = output<void>();
}
