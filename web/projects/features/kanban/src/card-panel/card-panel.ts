import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  input,
  output,
  untracked,
} from '@angular/core';
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import { type KanbanCard, type KanbanList, injectMessages } from '@corelog/core';
import { SelectField } from '@corelog/ui/select-field';
import { SidePanel } from '@corelog/ui/side-panel';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Textarea } from 'primeng/textarea';

import { CARD_PANEL_MESSAGES } from './card-panel.messages';

export interface CardSave {
  readonly title: string;
  readonly description: string;
  /** Destination list; the same list keeps the position of the card. */
  readonly listId: string;
}

/** Detail of a card. Viewers only read it. */
@Component({
  selector: 'app-card-panel',
  imports: [Button, InputText, ReactiveFormsModule, SelectField, SidePanel, Textarea],
  templateUrl: './card-panel.html',
  styleUrl: './card-panel.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardPanel {
  readonly card = input<KanbanCard | null>(null);
  readonly lists = input<readonly KanbanList[]>([]);
  readonly editable = input(false);
  readonly saving = input(false);
  readonly saved = output<CardSave>();
  readonly archiveRequested = output<void>();
  readonly deleteRequested = output<void>();
  readonly closed = output<void>();

  protected readonly t = injectMessages(CARD_PANEL_MESSAGES);
  protected readonly options = computed(() =>
    this.lists().map((list) => ({ value: list.id, label: list.name })),
  );
  protected readonly form = new FormGroup({
    title: new FormControl('', { nonNullable: true, validators: [Validators.required] }),
    description: new FormControl('', { nonNullable: true }),
    listId: new FormControl('', { nonNullable: true }),
  });

  private readonly cardId = computed(() => this.card()?.id ?? null);

  constructor() {
    // Fills the form when another card is opened, not when the board reloads under the same one.
    effect(() => {
      this.cardId();
      const editable = this.editable();
      untracked(() => {
        const card = this.card();
        this.form.reset({
          title: card?.title ?? '',
          description: card?.description ?? '',
          listId: card?.listId ?? '',
        });
        if (editable) this.form.enable();
        else this.form.disable();
      });
    });
  }

  protected submit(): void {
    const value = this.form.getRawValue();
    if (!this.editable() || value.title.trim() === '') return;
    this.saved.emit({ ...value, title: value.title.trim() });
  }
}
