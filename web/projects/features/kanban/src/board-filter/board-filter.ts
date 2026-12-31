import { ChangeDetectionStrategy, Component, computed, input, output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { type KanbanLabel } from '@corelog/core';
import { type SelectFieldOption, SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';

import { KANBAN_BACKGROUNDS } from '../board-form-dialog/board-form-dialog';
import { type CardFilter, EMPTY_CARD_FILTER, isFiltering } from './card-filter';

/** Search, label and due date filter above the board. It only reports the filter; the board applies it. */
@Component({
  selector: 'app-board-filter',
  imports: [Button, FormsModule, InputText, SelectField],
  templateUrl: './board-filter.html',
  styleUrl: './board-filter.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardFilter {
  readonly labels = input<readonly KanbanLabel[]>([]);
  readonly filter = input<CardFilter>(EMPTY_CARD_FILTER);
  readonly changed = output<CardFilter>();

  protected readonly dueOptions: readonly SelectFieldOption[] = [
    { value: 'all', label: 'Todas las fechas' },
    { value: 'overdue', label: 'Vencidas' },
    { value: 'with', label: 'Con fecha límite' },
    { value: 'done', label: 'Completadas' },
  ];
  protected readonly filtering = computed(() => isFiltering(this.filter()));

  protected labelText(label: KanbanLabel): string {
    const colour = KANBAN_BACKGROUNDS.find((c) => c.value === label.color)?.label ?? label.color;
    return label.name || colour;
  }

  protected onText(text: string): void {
    this.emit({ ...this.filter(), text });
  }

  protected toggleLabel(id: string): void {
    const current = this.filter().labelIds;
    const labelIds = current.includes(id) ? current.filter((x) => x !== id) : [...current, id];
    this.emit({ ...this.filter(), labelIds });
  }

  protected onDue(value: string | null): void {
    const due = value === 'overdue' || value === 'with' || value === 'done' ? value : 'all';
    this.emit({ ...this.filter(), due });
  }

  protected clear(): void {
    this.emit(EMPTY_CARD_FILTER);
  }

  private emit(filter: CardFilter): void {
    this.changed.emit(filter);
  }
}
