import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import { FormsModule } from '@angular/forms';
import {
  KanbanApiService,
  NotificationService,
  OrganizationApiService,
  type KanbanBoardContent,
  type KanbanCard,
  type KanbanLabel,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { DateField } from '@corelog/ui/date-field';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Observable, forkJoin, of } from 'rxjs';

import { KANBAN_BACKGROUNDS } from '../board-form-dialog/board-form-dialog';

interface Person {
  readonly id: string;
  readonly name: string;
}

/** Labels, people in charge and due date of a card. Every change is saved at once. */
@Component({
  selector: 'app-card-properties',
  imports: [Button, ConfirmModal, DateField, FormsModule, InputText, SelectField],
  templateUrl: './card-properties.html',
  styleUrl: './card-properties.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class CardProperties {
  readonly board = input.required<KanbanBoardContent>();
  readonly card = input.required<KanbanCard>();
  readonly editable = input(false);
  readonly changed = output<void>();

  private readonly api = inject(KanbanApiService);
  private readonly organizations = inject(OrganizationApiService);
  private readonly notify = inject(NotificationService);

  protected readonly colors = KANBAN_BACKGROUNDS;
  /** Who can see the board, and so can be put in charge of a card. */
  private readonly people = signal<Person[]>([]);
  protected readonly labelName = signal('');
  protected readonly labelColor = signal('red');
  /** Person just picked; cleared once the card shows them. */
  protected readonly picked = signal<string | null>(null);
  /** Date being typed or picked, saved when the field is left. */
  protected readonly due = signal<string | null>(null);
  /** Label waiting for confirmation before it is removed from the board. */
  protected readonly pendingLabel = signal<KanbanLabel | null>(null);
  protected readonly pendingLabelName = computed(() => {
    const label = this.pendingLabel();
    return label ? this.labelText(label) : '';
  });

  protected readonly assignees = computed(() => {
    const byId = new Map(this.people().map((person) => [person.id, person.name]));
    return this.card().assigneeIds.map((id) => ({ id, name: byId.get(id) ?? 'Otra persona' }));
  });
  protected readonly candidates = computed(() =>
    this.people()
      .filter((person) => !this.card().assigneeIds.includes(person.id))
      .map((person) => ({ value: person.id, label: person.name })),
  );

  private readonly boardId = computed(() => this.board().id);

  constructor() {
    effect(() => {
      const card = this.card();
      untracked(() => {
        this.due.set(card.dueDate);
        this.picked.set(null);
      });
    });
    effect(() => {
      this.boardId();
      untracked(() => this.loadPeople());
    });
  }

  protected labelText(label: KanbanLabel): string {
    return label.name || (this.colors.find((c) => c.value === label.color)?.label ?? label.color);
  }

  protected toggleLabel(id: string): void {
    const current = this.card().labelIds;
    const next = current.includes(id) ? current.filter((x) => x !== id) : [...current, id];
    this.apply(this.api.setCardLabels(this.card().id, next));
  }

  protected createLabel(): void {
    this.apply(this.api.createLabel(this.board().id, this.labelName().trim(), this.labelColor()));
    this.labelName.set('');
  }

  protected askDeleteLabel(label: KanbanLabel): void {
    this.pendingLabel.set(label);
  }

  protected confirmDeleteLabel(): void {
    const label = this.pendingLabel();
    if (!label) return;
    this.pendingLabel.set(null);
    this.apply(this.api.deleteLabel(label.id));
  }

  protected assign(userId: string | null): void {
    if (userId === null) return;
    this.picked.set(userId);
    this.apply(this.api.setCardAssignees(this.card().id, [...this.card().assigneeIds, userId]));
  }

  protected unassign(userId: string): void {
    const next = this.card().assigneeIds.filter((id) => id !== userId);
    this.apply(this.api.setCardAssignees(this.card().id, next));
  }

  protected saveDue(): void {
    const dueDate = this.due();
    if (dueDate === this.card().dueDate) return;
    this.apply(this.api.setCardDue(this.card().id, dueDate, this.card().done));
  }

  protected setDone(done: boolean): void {
    this.apply(this.api.setCardDue(this.card().id, this.card().dueDate, done));
  }

  /** Organization boards are visible to every member but guests; private ones to their members. */
  private loadPeople(): void {
    const board = this.board();
    const organization$ =
      board.visibility === 'org'
        ? this.organizations.listMembers(board.organizationId, { silent: true })
        : of([]);
    forkJoin([organization$, this.api.listMembers(board.id)]).subscribe({
      next: ([organization, members]) => {
        const people = new Map<string, string>();
        for (const person of organization) {
          if (person.role !== 'guest') {
            people.set(person.userId, person.displayName || person.name);
          }
        }
        for (const member of members) people.set(member.userId, member.name);
        this.people.set([...people].map(([id, name]) => ({ id, name })));
      },
      error: (error: unknown) => this.notify.error(error),
    });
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
