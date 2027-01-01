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
  type MeetingKind,
  type MeetingStatus,
  asApiError,
  LanguageService,
  MeetingApiService,
  type MeetingRoom,
  NotificationService,
  OrganizationStore,
  injectMessages,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader, PageHeaderActions } from '@corelog/ui/page-header';
import { Button } from 'primeng/button';

import { MeetingCreateDialog } from '../meeting-create-dialog/meeting-create-dialog';
import {
  meetingErrorMessage,
  meetingKindLabel,
  meetingStatusLabel,
  meetingTimeLabel,
} from '../meeting-format';
import { MEETINGS_PAGE_MESSAGES } from './meetings-page.messages';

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

  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(MEETINGS_PAGE_MESSAGES);

  protected readonly rooms = signal<readonly MeetingRoom[] | null>(null);
  protected readonly failure = signal<ApiError | null>(null);
  protected readonly creating = signal(false);
  protected readonly hasOrganization = computed(() => this.organizations.currentOrgId() !== null);
  protected readonly ready = computed(
    () => !this.hasOrganization() || this.rooms() !== null || this.failure() !== null,
  );
  protected readonly failureMessage = computed<string | undefined>(() => {
    const failure = this.failure();
    return failure ? meetingErrorMessage(failure, this.language()) : undefined;
  });

  protected kindLabel(kind: MeetingKind): string {
    return meetingKindLabel(kind, this.language());
  }

  protected statusLabel(status: MeetingStatus): string {
    return meetingStatusLabel(status, this.language());
  }

  protected timeLabel(kind: MeetingKind, startsAt: string | null): string {
    return meetingTimeLabel(kind, startsAt, this.language());
  }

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
    this.notify.success(this.t().created);
  }

  protected async copyLink(room: MeetingRoom): Promise<void> {
    try {
      await navigator.clipboard.writeText(room.joinUrl);
      this.notify.success(this.t().copied);
    } catch {
      this.notify.error(new Error(this.t().copyFailed));
    }
  }
}
