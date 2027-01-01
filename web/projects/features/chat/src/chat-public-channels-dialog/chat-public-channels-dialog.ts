import {
  ChangeDetectionStrategy,
  Component,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  ChatApiService,
  OrganizationStore,
  injectMessages,
  type ChatPublicChannel,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Subscription } from 'rxjs';

import { ChatStore } from '../chat-store';
import { PUBLIC_CHANNELS_MESSAGES } from './chat-public-channels-dialog.messages';

/** Pause after the last key before the search is sent. */
export const SEARCH_DEBOUNCE_MS = 300;
/** Channels per search; the directory shows the first matches only. */
export const SEARCH_LIMIT = 50;

/** Directory of the public channels of the active organization. Joining opens the channel. */
@Component({
  selector: 'app-chat-public-channels-dialog',
  imports: [Button, Dialog, EmptyState, ErrorState, FormsModule, InputText, LoadingSkeleton],
  templateUrl: './chat-public-channels-dialog.html',
  styleUrl: './chat-public-channels-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ChatPublicChannelsDialog {
  readonly open = input(false);
  readonly closed = output<void>();

  private readonly api = inject(ChatApiService);
  private readonly store = inject(ChatStore);
  private readonly organizations = inject(OrganizationStore);
  protected readonly t = injectMessages(PUBLIC_CHANNELS_MESSAGES);
  private request?: Subscription;
  private searchTimer: ReturnType<typeof setTimeout> | null = null;

  protected readonly query = signal('');
  protected readonly channels = signal<readonly ChatPublicChannel[] | null>(null);
  protected readonly failed = signal(false);
  protected readonly busyId = signal<string | null>(null);

  constructor() {
    // Each time the dialog opens, and when the organization changes, the search starts again.
    effect(() => {
      const open = this.open();
      const organizationId = this.organizations.currentOrgId();
      untracked(() => {
        if (open) {
          this.query.set('');
          this.load(organizationId);
        } else {
          this.cancelPending();
        }
      });
    });
  }

  protected onQuery(value: string): void {
    this.query.set(value);
    if (this.searchTimer !== null) {
      clearTimeout(this.searchTimer);
    }
    this.searchTimer = setTimeout(() => {
      this.searchTimer = null;
      this.reload();
    }, SEARCH_DEBOUNCE_MS);
  }

  protected reload(): void {
    this.load(this.organizations.currentOrgId());
  }

  /** A channel the user already belongs to is opened, others are joined first. */
  protected async openChannel(channel: ChatPublicChannel): Promise<void> {
    if (this.busyId() !== null) return;
    if (this.isMember(channel.id)) {
      this.store.select(channel.id);
      this.closed.emit();
      return;
    }
    this.busyId.set(channel.id);
    const joined = await this.store.join(channel.id);
    this.busyId.set(null);
    if (joined) {
      this.closed.emit();
    }
  }

  protected isMember(channelId: string): boolean {
    return (this.store.conversations() ?? []).some((item) => item.id === channelId);
  }

  private load(organizationId: string | null): void {
    this.cancelPending();
    this.failed.set(false);
    this.channels.set(null);
    if (organizationId === null) {
      this.channels.set([]);
      return;
    }
    const search = this.query().trim();
    this.request = this.api
      .listPublicChannels(organizationId, {
        query: search === '' ? undefined : search,
        limit: SEARCH_LIMIT,
      })
      .subscribe({
        next: (page) => this.channels.set(page.items),
        error: () => this.failed.set(true),
      });
  }

  private cancelPending(): void {
    this.request?.unsubscribe();
    this.request = undefined;
    if (this.searchTimer !== null) {
      clearTimeout(this.searchTimer);
      this.searchTimer = null;
    }
  }
}
