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
  type MeetingKind,
  type MeetingRoom,
  MeetingApiService,
  OrganizationStore,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';

import { MEETING_KIND_LABELS, localDateTimeToIso, meetingErrorMessage } from '../meeting-format';

/** Creates an instant, scheduled or persistent room in the active organization. */
@Component({
  selector: 'app-meeting-create-dialog',
  imports: [Button, Dialog, FormsModule, InputText, SelectField],
  templateUrl: './meeting-create-dialog.html',
  styleUrl: './meeting-create-dialog.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MeetingCreateDialog {
  readonly open = input(false);
  readonly closed = output<void>();
  readonly created = output<MeetingRoom>();

  private readonly api = inject(MeetingApiService);
  private readonly organizations = inject(OrganizationStore);

  protected readonly kinds: readonly { value: MeetingKind; label: string }[] = [
    { value: 'instant', label: MEETING_KIND_LABELS.instant },
    { value: 'scheduled', label: MEETING_KIND_LABELS.scheduled },
    { value: 'persistent', label: MEETING_KIND_LABELS.persistent },
  ];
  protected readonly kindHints: Readonly<Record<MeetingKind, string>> = {
    instant: 'Una sala para empezar ahora. Compartes el enlace y entras.',
    scheduled: 'Una sala con fecha y hora de inicio.',
    persistent: 'Una sala fija que puedes reutilizar cuando quieras.',
  };

  protected readonly kind = signal<MeetingKind>('instant');
  protected readonly title = signal('');
  protected readonly startsAt = signal('');
  protected readonly passcode = signal('');
  protected readonly saving = signal(false);
  protected readonly error = signal<string | null>(null);

  protected readonly titleValid = computed(() => this.title().trim().length > 0);
  protected readonly startValid = computed(
    () => this.kind() !== 'scheduled' || localDateTimeToIso(this.startsAt()) !== null,
  );
  protected readonly hasOrganization = computed(() => this.organizations.currentOrgId() !== null);
  protected readonly canSubmit = computed(
    () => !this.saving() && this.hasOrganization() && this.titleValid() && this.startValid(),
  );

  constructor() {
    // Each opening starts from an empty form.
    effect(() => {
      const isOpen = this.open();
      untracked(() => {
        if (isOpen) this.reset();
      });
    });
  }

  protected submit(): void {
    const organizationId = this.organizations.currentOrgId();
    if (!this.canSubmit() || organizationId === null) return;
    const passcode = this.passcode().trim();
    const startsAt = this.kind() === 'scheduled' ? localDateTimeToIso(this.startsAt()) : null;
    this.saving.set(true);
    this.error.set(null);
    this.api
      .createRoom({
        organizationId,
        kind: this.kind(),
        title: this.title().trim(),
        ...(startsAt ? { startsAt } : {}),
        ...(passcode ? { passcode } : {}),
      })
      .subscribe({
        next: (room) => {
          this.saving.set(false);
          this.created.emit(room);
          this.closed.emit();
        },
        error: (error: unknown) => {
          this.saving.set(false);
          this.error.set(meetingErrorMessage(error));
        },
      });
  }

  private reset(): void {
    this.kind.set('instant');
    this.title.set('');
    this.startsAt.set('');
    this.passcode.set('');
    this.saving.set(false);
    this.error.set(null);
  }
}
