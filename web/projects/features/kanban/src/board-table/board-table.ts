import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { LanguageService, injectMessages, type KanbanList } from '@corelog/core';
import { toIsoDate } from '@corelog/ui/date-field';

import { formatDueDate } from '../board-page/board-export';
import { BOARD_TABLE_MESSAGES } from './board-table.messages';
import {
  buildTableRows,
  nextSort,
  sortRows,
  type TableColumn,
  type TableRow,
  type TableSort,
} from './table-rows';

interface ColumnHead {
  readonly key: TableColumn;
  readonly label: string;
}

/**
 * The cards of the board as a table, one row each, with sortable columns. A row opens its card; the
 * table does not change anything itself.
 */
@Component({
  selector: 'app-board-table',
  templateUrl: './board-table.html',
  styleUrl: './board-table.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardTable {
  /** The lists as the board shows them: archived ones and filtered-out cards already left out. */
  readonly lists = input.required<readonly Pick<KanbanList, 'name' | 'cards'>[]>();
  readonly labels = input<readonly { readonly id: string; readonly name: string }[]>([]);
  readonly opened = output<string>();

  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(BOARD_TABLE_MESSAGES);
  protected readonly columns = computed<readonly ColumnHead[]>(() => {
    const names = this.t().columns;
    return [
      { key: 'title', label: names.title },
      { key: 'list', label: names.list },
      { key: 'people', label: names.people },
      { key: 'labels', label: names.labels },
      { key: 'due', label: names.due },
      { key: 'progress', label: names.progress },
    ];
  });
  /** Null keeps the board order. */
  protected readonly sort = signal<TableSort | null>(null);
  protected readonly rows = computed(() =>
    sortRows(buildTableRows(this.lists(), this.labels()), this.sort(), this.language()),
  );
  private readonly today = toIsoDate(new Date());

  protected toggleSort(column: TableColumn): void {
    this.sort.set(nextSort(this.sort(), column));
  }

  protected ariaSort(column: TableColumn): 'ascending' | 'descending' | 'none' {
    const sort = this.sort();
    if (sort === null || sort.column !== column) return 'none';
    return sort.direction === 'asc' ? 'ascending' : 'descending';
  }

  protected sortIcon(column: TableColumn): string {
    const state = this.ariaSort(column);
    if (state === 'ascending') return 'pi pi-sort-amount-up-alt';
    if (state === 'descending') return 'pi pi-sort-amount-down';
    return 'pi pi-sort-alt';
  }

  protected dueText(row: TableRow): string {
    return formatDueDate(row.dueDate);
  }

  protected overdue(row: TableRow): boolean {
    return !row.done && row.dueDate !== null && row.dueDate < this.today;
  }

  /** The title is a button for the keyboard; its click must not open the row a second time. */
  protected open(row: TableRow, event: Event): void {
    event.stopPropagation();
    this.opened.emit(row.id);
  }
}
