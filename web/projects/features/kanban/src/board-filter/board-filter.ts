import { ChangeDetectionStrategy, Component, computed, inject, input, output } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { LanguageService, injectMessages, type KanbanLabel } from '@corelog/core';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';

import { colourName } from '../board-form-dialog/board-form-dialog.messages';
import { BOARD_FILTER_MESSAGES } from './board-filter.messages';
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

  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(BOARD_FILTER_MESSAGES);
  protected readonly dueOptions = computed(() => [
    { value: 'all', label: this.t().all },
    { value: 'overdue', label: this.t().overdue },
    { value: 'with', label: this.t().withDate },
    { value: 'done', label: this.t().done },
  ]);
  protected readonly filtering = computed(() => isFiltering(this.filter()));

  protected labelText(label: KanbanLabel): string {
    return label.name || colourName(label.color, this.language());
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
