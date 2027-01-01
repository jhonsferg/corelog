import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  input,
  output,
  signal,
} from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { Button } from 'primeng/button';
import { Message } from 'primeng/message';
import { InputText } from 'primeng/inputtext';
import { Select } from 'primeng/select';
import {
  InvitationCreated,
  NotificationService,
  OrganizationStore,
  ROLE_LABEL_MESSAGES,
  OrgRole,
  injectMessages,
  isApiError,
} from '@corelog/core';
import { FieldControl, FieldRow } from '@corelog/ui/field-row';
import { AppTooltip } from '@corelog/ui/tooltip';

import { copyText } from '../shared/copy-text';
import { INVITE_ROWS_MESSAGES } from './invite-rows.messages';
import { InviteRow, InviteRowErrors, validateInviteRows } from './invite-rows';
import { INVITE_STEP_MESSAGES } from './invite-step.messages';

const INVITABLE_ROLES: readonly OrgRole[] = ['admin', 'member', 'guest'];

/** Wizard step 3 (optional): invitation emails with roles. No email is sent; the accept links are shown to copy. */
@Component({
  selector: 'app-invite-step',
  imports: [Button, InputText, Message, Select, FieldRow, FieldControl, AppTooltip, FormsModule],
  templateUrl: './invite-step.html',
  styleUrl: './invite-step.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class InviteStep {
  private readonly orgs = inject(OrganizationStore);
  private readonly notify = inject(NotificationService);
  private readonly destroyRef = inject(DestroyRef);
  private nextId = 2;

  readonly orgId = input.required<string>();
  /** Shows the "Atrás" action; the wizard passes it only when there is a previous step. */
  readonly showBack = input(false);
  readonly back = output<void>();
  readonly continued = output<void>();

  protected readonly t = injectMessages(INVITE_STEP_MESSAGES);
  private readonly rowTexts = injectMessages(INVITE_ROWS_MESSAGES);
  private readonly roleLabels = injectMessages(ROLE_LABEL_MESSAGES);

  protected readonly roleOptions = computed(() =>
    INVITABLE_ROLES.map((role) => ({ value: role, label: this.roleLabels()[role] })),
  );
  protected readonly rows = signal<InviteRow[]>([{ id: 1, email: '', role: 'member' }]);
  protected readonly rowErrors = signal<InviteRowErrors>({});
  protected readonly submitting = signal(false);
  protected readonly serverError = signal<string | null>(null);
  protected readonly created = signal<InvitationCreated[] | null>(null);

  protected roleLabel(role: OrgRole): string {
    return this.roleLabels()[role];
  }

  protected updateRow(id: number, patch: Partial<Pick<InviteRow, 'email' | 'role'>>): void {
    this.rows.update((current) =>
      current.map((row) => (row.id === id ? { ...row, ...patch } : row)),
    );
  }

  protected onEmailInput(id: number, event: Event): void {
    this.updateRow(id, { email: (event.target as HTMLInputElement).value });
  }

  protected removeRow(id: number): void {
    this.rows.update((current) =>
      current.length > 1 ? current.filter((row) => row.id !== id) : current,
    );
  }

  protected addRow(): void {
    this.rows.update((current) => [...current, { id: this.nextId, email: '', role: 'member' }]);
    this.nextId += 1;
  }

  protected onSubmit(event: Event): void {
    event.preventDefault();
    this.submit();
  }

  protected submit(): void {
    this.serverError.set(null);
    const { items, errors } = validateInviteRows(this.rows(), this.rowTexts());
    this.rowErrors.set(errors);
    if (Object.keys(errors).length > 0) return;
    if (items.length === 0) {
      this.continued.emit();
      return;
    }

    this.submitting.set(true);
    this.orgs
      .createInvitations(this.orgId(), items)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (list) => {
          this.submitting.set(false);
          this.created.set(list);
        },
        error: (error: unknown) => {
          this.submitting.set(false);
          this.serverError.set(isApiError(error) ? error.message : this.t().genericError);
        },
      });
  }

  protected async copyLink(url: string): Promise<void> {
    if (await copyText(url)) {
      this.notify.success(this.t().copied);
    } else {
      this.notify.error(this.t().copyFailed);
    }
  }
}
