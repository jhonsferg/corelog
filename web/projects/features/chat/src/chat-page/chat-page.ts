import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { OrganizationStore, injectMessages } from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader, PageHeaderActions } from '@corelog/ui/page-header';
import { Button } from 'primeng/button';

import { ChatConversationList } from '../chat-conversation-list/chat-conversation-list';
import { ChatConversationView } from '../chat-conversation-view/chat-conversation-view';
import { ChatNewConversationDialog } from '../chat-new-conversation-dialog/chat-new-conversation-dialog';
import { ChatPublicChannelsDialog } from '../chat-public-channels-dialog/chat-public-channels-dialog';
import { ChatStore } from '../chat-store';
import { CHAT_PAGE_MESSAGES } from './chat-page.messages';

/**
 * The chat screen: the conversations of the active organization beside the open one. The state
 * is provided here, so leaving the screen closes the live stream and drops what it showed.
 */
@Component({
  selector: 'app-chat-page',
  imports: [
    Button,
    ChatConversationList,
    ChatConversationView,
    ChatNewConversationDialog,
    ChatPublicChannelsDialog,
    EmptyState,
    PageContainer,
    PageHeader,
    PageHeaderActions,
  ],
  templateUrl: './chat-page.html',
  styleUrl: './chat-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  providers: [ChatStore],
})
export class ChatPage {
  private readonly organizations = inject(OrganizationStore);
  protected readonly store = inject(ChatStore);
  protected readonly t = injectMessages(CHAT_PAGE_MESSAGES);

  protected readonly creating = signal(false);
  protected readonly browsing = signal(false);
  protected readonly hasOrganization = computed(() => this.organizations.currentOrgId() !== null);
  protected readonly ready = computed(
    () => !this.hasOrganization() || this.store.conversations() !== null || this.store.listFailed(),
  );

  constructor() {
    // Every change of organization drops what was shown and loads that organization's chat.
    effect(() => {
      const organizationId = this.organizations.currentOrgId();
      untracked(() => {
        this.creating.set(false);
        this.browsing.set(false);
        this.store.switchOrganization(organizationId);
      });
    });
  }
}
