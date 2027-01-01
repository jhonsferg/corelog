import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { injectMessages, type KanbanList } from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { Button } from 'primeng/button';

import { ARCHIVED_MESSAGES } from './archived-dialog.messages';

/** Archived lists and cards of a board, with the way to bring them back. */
@Component({
  selector: 'app-archived-dialog',
  imports: [Button, Dialog],
  templateUrl: './archived-dialog.html',
  styleUrl: './archived-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ArchivedDialog {
  readonly open = input(false);
  /** Every list of the board, archived content included. */
  readonly lists = input<readonly KanbanList[]>([]);
  readonly editable = input(false);
  readonly listRestored = output<string>();
  readonly cardRestored = output<{ id: string; version: number }>();
  readonly closed = output<void>();

  protected readonly t = injectMessages(ARCHIVED_MESSAGES);
  protected readonly archivedLists = computed(() => this.lists().filter((list) => list.archived));
  protected readonly archivedCards = computed(() =>
    this.lists().flatMap((list) =>
      list.cards.filter((card) => card.archived).map((card) => ({ card, list: list.name })),
    ),
  );
}
