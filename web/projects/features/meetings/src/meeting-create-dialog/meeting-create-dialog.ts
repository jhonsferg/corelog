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
  LanguageService,
  MeetingApiService,
  OrganizationStore,
  injectMessages,
} from '@corelog/core';
import { Dialog } from '@corelog/ui/dialog';
import { SelectField } from '@corelog/ui/select-field';
import { Button } from 'primeng/button';
import { InputText } from 'primeng/inputtext';

import {
  localDateTimeToIso,
  meetingErrorMessage,
  meetingKindLabel,
} from '../meeting-format';
import { MEETING_CREATE_MESSAGES } from './meeting-create-dialog.messages';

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

  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(MEETING_CREATE_MESSAGES);
  protected readonly kinds = computed<readonly { value: MeetingKind; label: string }[]>(() => [
    { value: 'instant', label: meetingKindLabel('instant', this.language()) },
    { value: 'scheduled', label: meetingKindLabel('scheduled', this.language()) },
    { value: 'persistent', label: meetingKindLabel('persistent', this.language()) },
  ]);

  protected readonly kind = signal<MeetingKind>('instant');
  protected readonly title = signal('');
  protected readonly startsAt = signal('');
  protected readonly passcode = signal('');
  protected readonly saving = signal(false);
  /** The failed request; its text is read in the current language. */
  private readonly failure = signal<{ readonly error: unknown } | null>(null);
  protected readonly error = computed(() => {
    const failure = this.failure();
    return failure ? meetingErrorMessage(failure.error, this.language()) : null;
  });

  protected kindHint(kind: MeetingKind): string {
    const texts = this.t();
    switch (kind) {
      case 'instant':
        return texts.hintInstant;
      case 'scheduled':
        return texts.hintScheduled;
      case 'persistent':
        return texts.hintPersistent;
    }
  }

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
    this.failure.set(null);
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
          this.failure.set({ error });
        },
      });
  }

  private reset(): void {
    this.kind.set('instant');
    this.title.set('');
    this.startsAt.set('');
    this.passcode.set('');
    this.saving.set(false);
    this.failure.set(null);
  }
}
