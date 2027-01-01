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
import { FormControl, FormGroup, ReactiveFormsModule, Validators } from '@angular/forms';
import {
  KanbanApiService,
  LanguageService,
  NotificationService,
  injectMessages,
  type KanbanBackground,
  type KanbanBoard,
  type KanbanBoardInput,
  type KanbanTemplate,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';
import { Textarea } from 'primeng/textarea';
import { Subscription } from 'rxjs';

import { BOARD_FORM_MESSAGES, backgroundOptions } from './board-form-dialog.messages';

/** Creates a board, or edits, archives and deletes the one given. */
@Component({
  selector: 'app-board-form-dialog',
  imports: [Button, Dialog, InputText, ReactiveFormsModule, SelectField, Textarea],
  templateUrl: './board-form-dialog.html',
  styleUrl: './board-form-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class BoardFormDialog {
  readonly open = input(false);
  readonly board = input<KanbanBoard | null>(null);
  readonly saving = input(false);
  readonly saved = output<KanbanBoardInput>();
  readonly archiveToggled = output<void>();
  readonly deleteRequested = output<void>();
  readonly closed = output<void>();

  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(BOARD_FORM_MESSAGES);
  protected readonly backgrounds = computed(() => backgroundOptions(this.language()));
  protected readonly visibilities = computed(() => [
    { value: 'org', label: this.t().visibilityOrg },
    { value: 'private', label: this.t().visibilityPrivate },
  ]);
  private readonly api = inject(KanbanApiService);
  private readonly notify = inject(NotificationService);
  private templateRequest?: Subscription;

  /** Templates a new board can start from. Only loaded when creating. */
  protected readonly templates = signal<readonly KanbanTemplate[]>([]);
  /** The empty value means no template. Its label is the first option. */
  protected readonly templateOptions = computed(() => [
    { value: '', label: this.t().noTemplate },
    ...this.templates().map((template) => ({ value: template.key, label: template.name })),
  ]);

  protected readonly form = new FormGroup({
    name: new FormControl('', { nonNullable: true, validators: [Validators.required] }),
    description: new FormControl('', { nonNullable: true }),
    visibility: new FormControl<KanbanBoardInput['visibility']>('org', { nonNullable: true }),
    background: new FormControl<KanbanBackground>('blue', { nonNullable: true }),
    template: new FormControl('', { nonNullable: true }),
  });

  constructor() {
    effect(() => {
      if (!this.open()) {
        this.templateRequest?.unsubscribe();
        return;
      }
      const board = untracked(this.board);
      this.form.reset({
        name: board?.name ?? '',
        description: board?.description ?? '',
        visibility: board?.visibility ?? 'org',
        background: board?.background ?? 'blue',
        template: '',
      });
      if (board === null) untracked(() => this.loadTemplates());
    });
  }

  protected submit(): void {
    const value = this.form.getRawValue();
    if (value.name.trim() === '') {
      this.form.controls.name.markAsTouched();
      return;
    }
    const input: KanbanBoardInput = {
      name: value.name.trim(),
      description: value.description,
      visibility: value.visibility,
      background: value.background,
      // The template only applies on creation, and only when one was chosen.
      ...(this.board() === null && value.template !== '' ? { template: value.template } : {}),
    };
    this.saved.emit(input);
  }

  private loadTemplates(): void {
    this.templateRequest?.unsubscribe();
    this.templateRequest = this.api.listTemplates().subscribe({
      next: (templates) => this.templates.set(templates),
      error: (error: unknown) => this.notify.error(error),
    });
  }
}
