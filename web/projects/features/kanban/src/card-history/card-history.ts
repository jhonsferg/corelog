import { DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  effect,
  inject,
  input,
  signal,
  untracked,
} from '@angular/core';
import {
  KanbanApiService,
  LanguageService,
  NotificationService,
  injectMessages,
  type KanbanActivity,
} from '@corelog/core';
import { Subscription } from 'rxjs';

import { describeActivity, unknownActor } from '../activity-dialog/activity-sentences';
import { CARD_HISTORY_MESSAGES } from './card-history.messages';

/** History of one card, collapsed until the user asks for it. Reloads when the card changes. */
@Component({
  selector: 'app-card-history',
  imports: [DatePipe],
  templateUrl: './card-history.html',
  styleUrl: './card-history.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardHistory {
  readonly boardId = input.required<string>();
  readonly cardId = input.required<string>();
  /** The card version; a new value means the card changed, so the history is loaded again. */
  readonly version = input(0);

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private readonly language = inject(LanguageService).language;
  private request?: Subscription;

  protected readonly t = injectMessages(CARD_HISTORY_MESSAGES);
  protected readonly expanded = signal(false);
  /** Null while loading; the card's entries, newest first, once the server answers. */
  protected readonly entries = signal<readonly KanbanActivity[] | null>(null);
  protected readonly failed = signal(false);

  constructor() {
    inject(DestroyRef).onDestroy(() => this.request?.unsubscribe());
    effect(() => {
      const expanded = this.expanded();
      const boardId = this.boardId();
      const cardId = this.cardId();
      void this.version(); // tracked on purpose: a new version reloads the history
      if (!expanded) {
        this.request?.unsubscribe();
        return;
      }
      untracked(() => this.load(boardId, cardId));
    });
  }

  protected toggle(): void {
    this.expanded.update((value) => !value);
  }

  /** The name of who did it, or the placeholder once the account is gone. */
  protected actor(entry: KanbanActivity): string {
    return entry.actorName || unknownActor(this.language());
  }

  protected describe(entry: KanbanActivity): string {
    return describeActivity(entry, this.language());
  }

  private load(boardId: string, cardId: string): void {
    this.request?.unsubscribe();
    this.entries.set(null);
    this.failed.set(false);
    this.request = this.api.listActivity(boardId, cardId).subscribe({
      next: (entries) => this.entries.set(sortNewestFirst(entries)),
      error: (error: unknown) => {
        this.failed.set(true);
        this.notify.error(error);
      },
    });
  }
}

function sortNewestFirst(entries: readonly KanbanActivity[]): readonly KanbanActivity[] {
  return [...entries].sort(
    (a, b) => new Date(b.createdAt).getTime() - new Date(a.createdAt).getTime(),
  );
}
