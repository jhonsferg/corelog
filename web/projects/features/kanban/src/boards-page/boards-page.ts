import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Router, RouterLink } from '@angular/router';
import {
  KanbanApiService,
  NotificationService,
  OrganizationStore,
  injectMessages,
  type KanbanBoard,
  type KanbanBoardInput,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader, PageHeaderActions } from '@corelog/ui/page-header';
import { Button } from 'primeng/button';
import { Subscription } from 'rxjs';

import { BoardFormDialog } from '../board-form-dialog/board-form-dialog';
import { BOARDS_PAGE_MESSAGES } from './boards-page.messages';

/** Kanban boards of the active organization. */
@Component({
  selector: 'app-boards-page',
  imports: [
    BoardFormDialog,
    Button,
    EmptyState,
    ErrorState,
    LoadingSkeleton,
    PageContainer,
    PageHeader,
    PageHeaderActions,
    RouterLink,
  ],
  templateUrl: './boards-page.html',
  styleUrl: './boards-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardsPage {
  private readonly api = inject(KanbanApiService);
  private readonly organizations = inject(OrganizationStore);
  private readonly notify = inject(NotificationService);
  private readonly router = inject(Router);
  private readonly destroyRef = inject(DestroyRef);
  private request?: Subscription;

  protected readonly t = injectMessages(BOARDS_PAGE_MESSAGES);
  protected readonly boards = signal<KanbanBoard[] | null>(null);
  protected readonly failed = signal(false);
  protected readonly archived = signal(false);
  protected readonly creating = signal(false);
  protected readonly saving = signal(false);

  constructor() {
    // Reloads when the user switches organization or looks at the archived boards.
    effect(() => {
      this.organizations.currentOrgId();
      this.archived();
      untracked(() => this.load());
    });
  }

  protected load(): void {
    this.request?.unsubscribe();
    this.boards.set(null);
    this.failed.set(false);
    this.request = this.api
      .listBoards(this.archived())
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (boards) => this.boards.set(boards),
        error: () => this.failed.set(true),
      });
  }

  protected create(input: KanbanBoardInput): void {
    if (this.saving()) return;
    this.saving.set(true);
    this.api.createBoard(input).subscribe({
      next: (board) => {
        this.saving.set(false);
        this.creating.set(false);
        void this.router.navigate(['/kanban', board.id]);
      },
      error: (error: unknown) => {
        this.saving.set(false);
        this.notify.error(error);
      },
    });
  }
}
