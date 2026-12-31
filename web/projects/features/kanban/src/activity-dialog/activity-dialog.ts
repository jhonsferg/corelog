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
import { KanbanApiService, NotificationService, type KanbanActivity } from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { Subscription } from 'rxjs';

/** Sentence for each activity action. The detail is the destination list, the file name or the card title. */
const ACTIVITY_SENTENCES: Readonly<Record<string, (detail: string) => string>> = {
  'list.created': (detail) => `creó la lista ${quote(detail)}`,
  'card.created': (detail) => `creó la tarjeta ${quote(detail)}`,
  'card.renamed': (detail) => `renombró la tarjeta ${quote(detail)}`,
  'card.moved': (detail) => `movió una tarjeta a ${quote(detail)}`,
  'card.archived': (detail) => `archivó la tarjeta ${quote(detail)}`,
  'card.restored': (detail) => `recuperó la tarjeta ${quote(detail)}`,
  'card.deleted': (detail) => `eliminó la tarjeta ${quote(detail)}`,
  'card.due': (detail) => `cambió la fecha límite de ${quote(detail)}`,
  'card.assigned': (detail) => `cambió los responsables de ${quote(detail)}`,
  'comment.added': (detail) => `comentó en ${quote(detail)}`,
  'attachment.added': (detail) => `adjuntó ${quote(detail)}`,
  'attachment.removed': (detail) => `quitó el adjunto ${quote(detail)}`,
};

const UNKNOWN_ACTOR = 'Cuenta eliminada';

function quote(detail: string): string {
  return detail ? `«${detail}»` : '';
}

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
    return entry.actorName || UNKNOWN_ACTOR;
  }

  /** The Spanish sentence for the entry. Unknown actions show the raw code, so nothing is hidden. */
  protected describe(entry: KanbanActivity): string {
    const sentence = ACTIVITY_SENTENCES[entry.action];
    if (sentence === undefined)
      return entry.detail ? `${entry.action} ${entry.detail}` : entry.action;
    return sentence(entry.detail ?? '');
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
