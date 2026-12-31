import { ChangeDetectionStrategy, Component, inject, input, output } from '@angular/core';
import { KanbanApiService, NotificationService, type KanbanChecklist } from '@corelog/core';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Observable } from 'rxjs';

/** Checklists of a card. */
@Component({
  selector: 'app-card-checklists',
  imports: [Button, InputText],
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

  protected done(checklist: KanbanChecklist): number {
    return checklist.items.filter((item) => item.done).length;
  }

  protected addChecklist(input: HTMLInputElement): void {
    const title = input.value.trim();
    if (!title) return;
    input.value = '';
    this.apply(this.api.createChecklist(this.cardId(), title));
  }

  protected removeChecklist(id: string): void {
    this.apply(this.api.deleteChecklist(id));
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
