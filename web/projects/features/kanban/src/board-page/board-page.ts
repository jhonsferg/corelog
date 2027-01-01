import { CdkDrag, CdkDragDrop, CdkDragHandle, CdkDropList } from '@angular/cdk/drag-drop';
import { DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import {
  DocumentsApiService,
  KanbanApiService,
  LanguageService,
  NotificationService,
  OrganizationStore,
  canComment,
  canEdit,
  connectLiveReload,
  injectMessages,
  type DocumentTemplateId,
  type KanbanBoardContent,
  type KanbanBoardInput,
  type KanbanCard,
  type KanbanCardDetail,
  type KanbanLabel,
  type KanbanList,
} from '@corelog/core';
import { toIsoDate } from '@corelog/ui/date-field';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader, PageHeaderActions } from '@corelog/ui/page-header';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Observable, finalize, map } from 'rxjs';

import { ActivityDialog } from '../activity-dialog/activity-dialog';
import { ArchivedDialog } from '../archived-dialog/archived-dialog';
import { BoardCalendar } from '../board-calendar/board-calendar';
import { BoardFilter } from '../board-filter/board-filter';
import { EMPTY_CARD_FILTER, isFiltering, matchesFilter } from '../board-filter/card-filter';
import { BoardFormDialog } from '../board-form-dialog/board-form-dialog';
import { BoardTable } from '../board-table/board-table';
import { CardAttachments } from '../card-attachments/card-attachments';
import { CardChecklists } from '../card-checklists/card-checklists';
import { CardComments } from '../card-comments/card-comments';
import { CardHistory } from '../card-history/card-history';
import { CardPanel, type CardSave } from '../card-panel/card-panel';
import { CardProperties } from '../card-properties/card-properties';
import { MembersDialog } from '../members-dialog/members-dialog';
import { buildBoardExport, MAX_ROWS } from './board-export';
import { afterIdAt, moveCard, moveList } from './board-moves';
import { BOARD_PAGE_MESSAGES } from './board-page.messages';
import { type BoardView, boardViewOptions, parseBoardView, viewQueryParam } from './board-view';

interface PendingDelete {
  readonly kind: 'board' | 'card';
  readonly id: string;
  readonly name: string;
}

/**
 * One board: lists side by side with their cards. Moves show at once and are then confirmed with the
 * server; every change reloads the board, so the screen ends up as the server has it.
 */
@Component({
  selector: 'app-board-page',
  imports: [
    ActivityDialog,
    ArchivedDialog,
    BoardCalendar,
    BoardFilter,
    BoardFormDialog,
    BoardTable,
    Button,
    CardAttachments,
    CardChecklists,
    CardComments,
    CardHistory,
    CardPanel,
    CardProperties,
    CdkDrag,
    CdkDragHandle,
    CdkDropList,
    ConfirmModal,
    DatePipe,
    ErrorState,
    InputText,
    LoadingSkeleton,
    MembersDialog,
    PageContainer,
    PageHeader,
    PageHeaderActions,
    RouterLink,
  ],
  templateUrl: './board-page.html',
  styleUrl: './board-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardPage {
  private readonly api = inject(KanbanApiService);
  private readonly documents = inject(DocumentsApiService);
  private readonly organizations = inject(OrganizationStore);
  private readonly notify = inject(NotificationService);
  private readonly router = inject(Router);
  private readonly route = inject(ActivatedRoute);
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(BOARD_PAGE_MESSAGES);
  private readonly boardId = toSignal(
    this.route.paramMap.pipe(map((params) => params.get('boardId') ?? '')),
    { initialValue: '' },
  );
  /** Card named by the `card` query parameter, as in a notification link. */
  private readonly cardParam = toSignal(
    this.route.queryParamMap.pipe(map((params) => params.get('card'))),
    { initialValue: null },
  );
  /** Card from the URL already handled, so that closing its panel does not open it again. */
  private handledCard: string | null = null;
  /** Reads, writes and a drag in progress: a live reload of the board waits for them. */
  private reads = 0;
  private writes = 0;
  private dragging = false;
  /** The `view` query parameter, read back as the view shown. */
  private readonly viewParam = toSignal(
    this.route.queryParamMap.pipe(map((params) => params.get('view'))),
    { initialValue: null },
  );

  /** The board with everything, archived content included. */
  protected readonly board = signal<KanbanBoardContent | null>(null);
  protected readonly failed = signal(false);
  protected readonly saving = signal(false);
  protected readonly openCardId = signal<string | null>(null);
  protected readonly settingsOpen = signal(false);
  protected readonly membersOpen = signal(false);
  protected readonly archivedOpen = signal(false);
  protected readonly activityOpen = signal(false);
  protected readonly pendingDelete = signal<PendingDelete | null>(null);
  /** List whose "new card" field is open. */
  protected readonly addingTo = signal<string | null>(null);
  protected readonly renaming = signal<string | null>(null);

  /** Editors and owners change the content of an open board. */
  protected readonly editable = computed(() => {
    const board = this.board();
    return board !== null && canEdit(board.role) && !board.archived;
  });
  /** Commenters, editors and owners comment on the cards of an open board. */
  protected readonly commentable = computed(() => {
    const board = this.board();
    return board !== null && canComment(board.role) && !board.archived;
  });
  protected readonly lists = computed(() =>
    (this.board()?.lists ?? [])
      .filter((list) => !list.archived)
      .map((list) => ({ ...list, cards: list.cards.filter((card) => !card.archived) })),
  );
  protected readonly filter = signal(EMPTY_CARD_FILTER);
  protected readonly filtering = computed(() => isFiltering(this.filter()));
  /** The lists as shown: positions are only meaningful when nothing is filtered out. */
  protected readonly shownLists = computed(() => {
    const today = toIsoDate(new Date());
    return this.lists().map((list) => ({
      ...list,
      cards: list.cards.filter((card) => matchesFilter(card, this.filter(), today)),
    }));
  });
  /** The cards as shown, in every view: the table and the calendar read them from here. */
  protected readonly shownCards = computed(() => this.shownLists().flatMap((list) => list.cards));
  protected readonly viewOptions = computed(() => boardViewOptions(this.language()));
  /** The view shown. The board is the default; the `view` query parameter keeps the others. */
  protected readonly view = computed(() => parseBoardView(this.viewParam()));
  protected readonly listIds = computed(() => this.lists().map((list) => `cards-${list.id}`));
  protected readonly openCard = computed(
    () =>
      this.lists()
        .flatMap((list) => list.cards)
        .find((card) => card.id === this.openCardId()) ?? null,
  );

  /** Checklists and comments of the open card. */
  protected readonly detail = signal<KanbanCardDetail | null>(null);

  constructor() {
    effect(() => {
      this.openCardId();
      untracked(() => {
        this.detail.set(null);
        this.loadDetail();
      });
    });
    effect(() => {
      this.boardId();
      untracked(() => {
        this.board.set(null);
        this.filter.set(EMPTY_CARD_FILTER);
        this.handledCard = null;
        this.load();
      });
    });
    // A card named in the URL opens once its board is loaded, also when the board is already shown.
    // An id that is not on the board is ignored.
    effect(() => {
      const cardId = this.cardParam();
      const board = this.board();
      untracked(() => {
        if (!cardId) {
          this.handledCard = null;
          return;
        }
        if (!board || board.id !== this.boardId() || cardId === this.handledCard) return;
        this.handledCard = cardId;
        const onBoard = this.lists().some((list) => list.cards.some((card) => card.id === cardId));
        if (onBoard) this.openCardId.set(cardId);
      });
    });
    // Closing the card by any path (panel, save, archive, delete) drops the `card` parameter.
    let shownCard: string | null = null;
    effect(() => {
      const open = this.openCardId();
      untracked(() => {
        if (shownCard !== null && open === null && this.cardParam() !== null) {
          void this.router.navigate([], {
            relativeTo: this.route,
            queryParams: { card: null },
            queryParamsHandling: 'merge',
            replaceUrl: true,
          });
        }
        shownCard = open;
      });
    });
    // The board belongs to one organization: switching to another one leaves it.
    effect(() => {
      const organization = this.organizations.currentOrgId();
      const board = untracked(this.board);
      if (board && organization !== board.organizationId) {
        void this.router.navigate(['/kanban']);
      }
    });
    // Another member changed this board: read it again in the background.
    const organizationId = this.organizations.currentOrgId();
    if (organizationId) {
      connectLiveReload({
        organizationId,
        relevant: (change) =>
          change.type === 'kanban.board_changed' && change.boardId === this.boardId(),
        reload: () => this.load(),
        busy: () => this.dragging || this.reads > 0 || this.writes > 0 || this.saving(),
      });
    }
  }

  protected load(): void {
    const id = this.boardId();
    if (!id) return;
    this.failed.set(false);
    this.reads += 1;
    this.api
      .getBoard(id, true)
      .pipe(finalize(() => (this.reads -= 1)))
      .subscribe({
        next: (board) => {
          if (board.id === this.boardId()) this.board.set(board);
        },
        error: () => this.failed.set(true),
      });
  }

  /** A drag started or ended. A live reload waits while the user drags. */
  protected dragStarted(): void {
    this.dragging = true;
  }

  protected dragEnded(): void {
    this.dragging = false;
  }

  /** Shows another view. The choice goes into the URL, so a reload or a shared link keeps it. */
  protected setView(view: BoardView): void {
    void this.router.navigate([], {
      relativeTo: this.route,
      queryParams: { view: viewQueryParam(view) },
      queryParamsHandling: 'merge',
      replaceUrl: true,
    });
  }

  /** Reloads the open card and the board, whose tiles summarise it. */
  protected cardChanged(): void {
    this.loadDetail();
    this.load();
  }

  protected labelsOf(card: KanbanCard): KanbanLabel[] {
    return (this.board()?.labels ?? []).filter((label) => card.labelIds.includes(label.id));
  }

  protected overdue(card: KanbanCard): boolean {
    return !card.done && card.dueDate !== null && card.dueDate < toIsoDate(new Date());
  }

  private loadDetail(): void {
    const id = this.openCardId();
    if (!id) return;
    this.api.getCard(id).subscribe({
      next: (detail) => {
        if (detail.id === this.openCardId()) this.detail.set(detail);
      },
      error: (error: unknown) => this.notify.error(error),
    });
  }

  protected exportBoard(): void {
    const board = this.board();
    if (!board) return;
    this.api.exportBoard(board.id, board.name).subscribe({
      error: (error: unknown) => this.notify.error(error),
    });
  }

  protected exportPdf(): void {
    this.exportTable('table-report', 'pdf');
  }

  protected exportExcel(): void {
    this.exportTable('table-workbook', 'xlsx');
  }

  /** The board as shown (archived lists and cards left out), one row per card, saved by the API. */
  private exportTable(templateId: DocumentTemplateId, extension: 'pdf' | 'xlsx'): void {
    const board = this.board();
    if (!board) return;
    const { table, omitted } = buildBoardExport(
      {
        name: board.name,
        labels: board.labels,
        lists: this.lists(),
      },
      this.language(),
    );
    this.documents.generate(templateId, table, `${table.title}.${extension}`).subscribe({
      next: () => {
        if (omitted > 0) this.notify.info(this.t().exportLimit(MAX_ROWS, omitted));
      },
      error: (error: unknown) => this.notify.error(error),
    });
  }

  protected addList(input: HTMLInputElement): void {
    const name = input.value.trim();
    if (!name) return;
    input.value = '';
    this.apply(this.api.createList(this.boardId(), name));
  }

  protected rename(list: KanbanList, value: string): void {
    const name = value.trim();
    if (this.renaming() !== list.id) return;
    this.renaming.set(null);
    if (name && name !== list.name) this.apply(this.api.updateList(list.id, { name }));
  }

  protected archiveList(list: KanbanList): void {
    this.apply(this.api.updateList(list.id, { archived: true }));
  }

  protected restoreList(id: string): void {
    this.archivedOpen.set(false);
    this.apply(this.api.updateList(id, { archived: false }));
  }

  /** Adds a card and keeps the field open, so several can be typed in a row. */
  protected addCard(list: KanbanList, input: HTMLInputElement): void {
    const title = input.value.trim();
    if (!title) return;
    input.value = '';
    this.apply(this.api.createCard(list.id, title));
  }

  protected dropList(event: CdkDragDrop<unknown>): void {
    if (event.previousIndex === event.currentIndex) return;
    const board = this.board();
    const moved = this.lists()[event.previousIndex];
    if (!board || !moved) return;
    const order = moveList(this.lists(), event.previousIndex, event.currentIndex);
    this.board.set({
      ...board,
      lists: [...order.map((list) => this.full(list.id)), ...board.lists.filter((l) => l.archived)],
    });
    this.apply(this.api.moveList(moved.id, afterIdAt(order, event.currentIndex)));
  }

  protected dropCard(event: CdkDragDrop<string>): void {
    const from = event.previousContainer.data;
    const to = event.container.data;
    if (from === to && event.previousIndex === event.currentIndex) return;
    const board = this.board();
    const card = event.item.data as KanbanCard;
    if (!board) return;
    const lists = moveCard(this.lists(), card.id, to, event.currentIndex);
    const target = lists.find((list) => list.id === to)!;
    this.board.set({
      ...board,
      lists: board.lists.map((list) => {
        const visible = lists.find((l) => l.id === list.id);
        return visible
          ? { ...list, cards: [...visible.cards, ...list.cards.filter((c) => c.archived)] }
          : list;
      }),
    });
    this.apply(this.api.moveCard(card.id, to, afterIdAt(target.cards, event.currentIndex)));
  }

  protected saveCard(change: CardSave): void {
    const card = this.openCard();
    if (!card || this.saving()) return;
    this.saving.set(true);
    const { title, description, listId } = change;
    this.api.updateCard(card.id, { title, description, version: card.version }).subscribe({
      next: () => {
        this.saving.set(false);
        this.openCardId.set(null);
        if (listId === card.listId) {
          this.load();
          return;
        }
        // Moved from the panel: it goes to the end of the other list.
        const target = this.lists().find((list) => list.id === listId);
        this.apply(this.api.moveCard(card.id, listId, target?.cards.at(-1)?.id ?? null));
      },
      error: (error: unknown) => {
        this.saving.set(false);
        this.notify.error(error);
        this.load();
      },
    });
  }

  protected archiveCard(): void {
    const card = this.openCard();
    if (!card) return;
    this.openCardId.set(null);
    this.apply(this.api.updateCard(card.id, { archived: true, version: card.version }));
  }

  protected restoreCard(card: { id: string; version: number }): void {
    this.archivedOpen.set(false);
    this.apply(this.api.updateCard(card.id, { archived: false, version: card.version }));
  }

  protected saveBoard(input: KanbanBoardInput): void {
    const board = this.board();
    if (!board) return;
    this.settingsOpen.set(false);
    this.apply(this.api.updateBoard(board.id, { ...input, version: board.version }));
  }

  protected toggleArchived(): void {
    const board = this.board();
    if (!board) return;
    this.settingsOpen.set(false);
    this.apply(
      this.api.updateBoard(board.id, { archived: !board.archived, version: board.version }),
    );
  }

  protected askDeleteBoard(): void {
    const board = this.board();
    if (!board) return;
    this.settingsOpen.set(false);
    this.pendingDelete.set({ kind: 'board', id: board.id, name: board.name });
  }

  protected askDeleteCard(): void {
    const card = this.openCard();
    if (!card) return;
    this.openCardId.set(null);
    this.pendingDelete.set({ kind: 'card', id: card.id, name: card.title });
  }

  protected confirmDelete(): void {
    const pending = this.pendingDelete();
    if (!pending) return;
    this.pendingDelete.set(null);
    if (pending.kind === 'card') {
      this.apply(this.api.deleteCard(pending.id));
      return;
    }
    this.api.deleteBoard(pending.id).subscribe({
      next: () => void this.router.navigate(['/kanban']),
      error: (error: unknown) => this.notify.error(error),
    });
  }

  private full(id: string): KanbanList {
    return this.board()!.lists.find((list) => list.id === id)!;
  }

  private apply(change: Observable<unknown>): void {
    this.writes += 1;
    change.pipe(finalize(() => (this.writes -= 1))).subscribe({
      next: () => this.load(),
      error: (error: unknown) => {
        this.notify.error(error);
        this.load();
      },
    });
  }
}
