import { ChangeDetectionStrategy, Component, computed, input, output, signal } from '@angular/core';
import { type KanbanList } from '@corelog/core';
import { toIsoDate } from '@corelog/ui/date-field';

import { formatDueDate } from '../board-page/board-export';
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

  protected readonly columns: readonly ColumnHead[] = [
    { key: 'title', label: 'Tarjeta' },
    { key: 'list', label: 'Lista' },
    { key: 'people', label: 'Responsables' },
    { key: 'labels', label: 'Etiquetas' },
    { key: 'due', label: 'Vence' },
    { key: 'progress', label: 'Tareas' },
  ];
  /** Null keeps the board order. */
  protected readonly sort = signal<TableSort | null>(null);
  protected readonly rows = computed(() =>
    sortRows(buildTableRows(this.lists(), this.labels()), this.sort()),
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
