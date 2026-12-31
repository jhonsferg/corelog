import {
  ChangeDetectionStrategy,
  Component,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import {
  KanbanApiService,
  NotificationService,
  injectMessages,
  type KanbanChecklist,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Observable } from 'rxjs';

import { CARD_CHECKLISTS_MESSAGES } from './card-checklists.messages';

/** Checklists of a card. Deleting a checklist asks first; single tasks are removed at once. */
@Component({
  selector: 'app-card-checklists',
  imports: [Button, ConfirmModal, InputText],
  templateUrl: './card-checklists.html',
  styleUrl: './card-checklists.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardChecklists {
  readonly cardId = input.required<string>();
  readonly checklists = input<readonly KanbanChecklist[]>([]);
  readonly editable = input(false);
  readonly changed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);

  protected readonly t = injectMessages(CARD_CHECKLISTS_MESSAGES);

  /** Checklist waiting for confirmation before it is deleted with its tasks. */
  protected readonly pendingChecklist = signal<KanbanChecklist | null>(null);
  protected readonly pendingDescription = computed(() => {
    const checklist = this.pendingChecklist();
    if (!checklist) return '';
    return this.t().deletePrompt(checklist.title, checklist.items.length);
  });

  protected done(checklist: KanbanChecklist): number {
    return checklist.items.filter((item) => item.done).length;
  }

  protected addChecklist(input: HTMLInputElement): void {
    const title = input.value.trim();
    if (!title) return;
    input.value = '';
    this.apply(this.api.createChecklist(this.cardId(), title));
  }

  protected askDeleteChecklist(checklist: KanbanChecklist): void {
    this.pendingChecklist.set(checklist);
  }

  protected confirmDeleteChecklist(): void {
    const checklist = this.pendingChecklist();
    if (!checklist) return;
    this.pendingChecklist.set(null);
    this.apply(this.api.deleteChecklist(checklist.id));
  }

  protected addItem(checklistId: string, input: HTMLInputElement): void {
    const text = input.value.trim();
    if (!text) return;
    input.value = '';
    this.apply(this.api.createChecklistItem(checklistId, text));
  }

  protected toggle(id: string, done: boolean): void {
    this.apply(this.api.updateChecklistItem(id, { done }));
  }

  protected removeItem(id: string): void {
    this.apply(this.api.deleteChecklistItem(id));
  }

  private apply(change: Observable<unknown>): void {
    change.subscribe({
      next: () => this.changed.emit(),
      error: (error: unknown) => {
        this.notify.error(error);
        this.changed.emit();
      },
    });
  }
}
