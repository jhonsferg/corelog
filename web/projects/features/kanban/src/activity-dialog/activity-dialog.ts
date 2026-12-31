import { DatePipe } from '@angular/common';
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
import {
  KanbanApiService,
  LanguageService,
  NotificationService,
  injectMessages,
  type KanbanActivity,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { Subscription } from 'rxjs';

import { ACTIVITY_MESSAGES } from './activity-dialog.messages';
import { describeActivity, unknownActor } from './activity-sentences';

/** Activity feed of a board, newest first. Loads each time it opens. */
@Component({
  selector: 'app-activity-dialog',
  imports: [DatePipe, Dialog],
  templateUrl: './activity-dialog.html',
  styleUrl: './activity-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ActivityDialog {
  readonly open = input(false);
  readonly boardId = input.required<string>();
  readonly closed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(ACTIVITY_MESSAGES);
  private request?: Subscription;

  /** Null while loading; the feed, newest first, once the server answers. */
  protected readonly entries = signal<readonly KanbanActivity[] | null>(null);
  protected readonly failed = signal(false);

  constructor() {
    effect(() => {
      if (!this.open()) {
        this.request?.unsubscribe();
        return;
      }
      const boardId = this.boardId();
      untracked(() => this.load(boardId));
    });
  }

  /** The name of who did it, or the placeholder once the account is gone. */
  protected actor(entry: KanbanActivity): string {
    return entry.actorName || unknownActor(this.language());
  }

  protected describe(entry: KanbanActivity): string {
    return describeActivity(entry, this.language());
  }

  private load(boardId: string): void {
    this.request?.unsubscribe();
    this.entries.set(null);
    this.failed.set(false);
    this.request = this.api.listActivity(boardId).subscribe({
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
