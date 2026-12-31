import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  type ApiError,
  asApiError,
  MeetingApiService,
  type MeetingRoom,
  NotificationService,
  OrganizationStore,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader, PageHeaderActions } from '@corelog/ui/page-header';
import { Button } from 'primeng/button';

import { MeetingCreateDialog } from '../meeting-create-dialog/meeting-create-dialog';
import {
  MEETING_KIND_LABELS,
  MEETING_STATUS_LABELS,
  meetingErrorMessage,
  meetingTimeLabel,
} from '../meeting-format';

/** Rooms of the active organization, with the link to each and the way to create one. */
@Component({
  selector: 'app-meetings-page',
  imports: [
    Button,
    EmptyState,
    ErrorState,
    LoadingSkeleton,
    MeetingCreateDialog,
    PageContainer,
    PageHeader,
    PageHeaderActions,
    RouterLink,
  ],
  templateUrl: './meetings-page.html',
  styleUrl: './meetings-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class MeetingsPage {
  private readonly api = inject(MeetingApiService);
  private readonly organizations = inject(OrganizationStore);
  private readonly notify = inject(NotificationService);
  private loadGeneration = 0;

  protected readonly kindLabels = MEETING_KIND_LABELS;
  protected readonly statusLabels = MEETING_STATUS_LABELS;
  protected readonly timeLabel = meetingTimeLabel;

  protected readonly rooms = signal<readonly MeetingRoom[] | null>(null);
  protected readonly failure = signal<ApiError | null>(null);
  protected readonly creating = signal(false);
  protected readonly hasOrganization = computed(() => this.organizations.currentOrgId() !== null);
  protected readonly ready = computed(
    () => !this.hasOrganization() || this.rooms() !== null || this.failure() !== null,
  );
  protected readonly failureMessage = computed<string | undefined>(() => {
    const failure = this.failure();
    return failure ? meetingErrorMessage(failure) : undefined;
  });

  constructor() {
    // Every change of organization drops the rooms shown and loads those of the new one.
    effect(() => {
      const organizationId = this.organizations.currentOrgId();
      untracked(() => {
        this.creating.set(false);
        this.load(organizationId);
      });
    });
  }

  protected load(organizationId: string | null = this.organizations.currentOrgId()): void {
    const generation = ++this.loadGeneration;
    this.rooms.set(null);
    this.failure.set(null);
    if (organizationId === null) return;
    this.api.listRooms(organizationId).subscribe({
      next: (rooms) => {
        if (generation === this.loadGeneration) this.rooms.set(rooms);
      },
      error: (error: unknown) => {
        if (generation === this.loadGeneration) this.failure.set(asApiError(error));
      },
    });
  }

  protected onCreated(room: MeetingRoom): void {
    this.rooms.update((list) => [room, ...(list ?? []).filter((item) => item.id !== room.id)]);
    this.notify.success('Reunión creada. Ya puedes compartir el enlace.');
  }

  protected async copyLink(room: MeetingRoom): Promise<void> {
    try {
      await navigator.clipboard.writeText(room.joinUrl);
      this.notify.success('Enlace copiado.');
    } catch {
      this.notify.error(new Error('No se pudo copiar el enlace. Cópialo desde la reunión.'));
    }
  }
}
