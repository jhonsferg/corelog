import {
  ChangeDetectionStrategy,
  Component,
  DOCUMENT,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { ActivatedRoute, RouterLink } from '@angular/router';
import {
  type MeetingKind,
  type MeetingLobbyRequest,
  type MeetingParticipant,
  type MeetingStatus,
  type MeetingTrackSource,
  LanguageService,
  NotificationService,
  OrganizationStore,
  injectMessages,
} from '@corelog/core';
import { ConfirmModal } from '@corelog/ui/confirm-modal';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { AppTooltip } from '@corelog/ui/tooltip';
import { Button } from 'primeng/button';
import { map } from 'rxjs';

import { MeetingHostPanel } from '../meeting-host-panel/meeting-host-panel';
import { MeetingTileView } from '../meeting-tile/meeting-tile';
import {
  isHost,
  isModerator,
  meetingErrorMessage,
  meetingKindLabel,
  meetingStatusLabel,
} from '../meeting-format';
import { meetingJoinLink } from '../meeting-link';
import { MeetingRoomStore } from '../meeting-room-store';
import { MEETING_ROOM_MESSAGES } from './meeting-room-page.messages';

/** What the screen shows: the stages of one visit to a room. */
type RoomView = 'loading' | 'failed' | 'preview' | 'waiting' | 'call' | 'exit';

/**
 * The room screen for signed-in members: the preflight with the device choice, the lobby wait,
 * the call grid with its controls, and the moderation panel for hosts and co-hosts. The store is
 * provided here, so leaving the screen leaves the call and releases the camera and the microphone.
 */
@Component({
  selector: 'app-meeting-room-page',
  imports: [
    AppTooltip,
    Button,
    ConfirmModal,
    ErrorState,
    LoadingSkeleton,
    MeetingHostPanel,
    MeetingTileView,
    PageContainer,
    RouterLink,
  ],
  templateUrl: './meeting-room-page.html',
  styleUrl: './meeting-room-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
  providers: [MeetingRoomStore],
})
export class MeetingRoomPage {
  protected readonly store = inject(MeetingRoomStore);
  private readonly route = inject(ActivatedRoute);
  private readonly organizations = inject(OrganizationStore);
  private readonly notify = inject(NotificationService);
  private readonly document = inject(DOCUMENT);

  protected readonly call = this.store.call;
  private readonly language = inject(LanguageService).language;
  protected readonly t = injectMessages(MEETING_ROOM_MESSAGES);
  /** Browsers without screen capture (most phones) hide the share button. */
  protected readonly canShareScreen =
    typeof navigator !== 'undefined' &&
    typeof navigator.mediaDevices?.getDisplayMedia === 'function';

  private readonly slug = toSignal(
    this.route.paramMap.pipe(map((params) => params.get('slug') ?? '')),
    { initialValue: '' },
  );

  /** Room and organization the screen last loaded, so a repeated signal does not read them again. */
  private loadedKey: string | null = null;
  protected readonly micChoice = signal(true);
  protected readonly panelOpen = signal(false);
  protected readonly confirmingEnd = signal(false);

  protected readonly preflight = this.store.preflight;
  protected readonly loadStatus = this.store.loadStatus;
  protected readonly phase = this.store.phase;
  protected readonly myRole = this.store.myRole;
  protected readonly view = computed<RoomView>(() => {
    if (this.loadStatus() === 'loading') return 'loading';
    if (this.loadStatus() === 'failed') return 'failed';
    switch (this.phase()) {
      case 'preview':
      case 'joining':
        return 'preview';
      case 'waiting':
        return 'waiting';
      case 'in-call':
        return 'call';
      default:
        return 'exit';
    }
  });
  protected readonly failureMessage = computed<string | undefined>(() => {
    const failure = this.store.loadFailure();
    return failure ? meetingErrorMessage(failure, this.language()) : undefined;
  });
  protected readonly closed = computed(() => {
    const status = this.preflight()?.status;
    return status === 'ended' || status === 'expired';
  });
  protected readonly canJoin = computed(
    () => this.preflight() !== null && !this.closed() && this.phase() === 'preview',
  );
  protected readonly moderator = computed(() => isModerator(this.myRole()));
  protected readonly host = computed(() => isHost(this.myRole()));
  /** Count of the lobby on the moderation toggle, so a host sees waiting people with the panel shut. */
  protected readonly waitingBadge = computed(() => {
    const count = this.store.lobbyRequests().length;
    return count > 0 ? String(count) : undefined;
  });
  protected readonly exitTitle = computed(() =>
    this.phase() === 'ended' ? this.t().exitEnded : this.t().exitLeft,
  );

  /** Address other people open to join this room. */
  protected readonly joinLink = computed(() =>
    meetingJoinLink(this.document.location.origin, this.slug()),
  );
  /** Shared screens come first, so a shared screen takes the top row of the grid. */
  protected readonly tiles = computed(() =>
    [...this.store.tiles()].sort(
      (a, b) => Number(b.kind === 'screen') - Number(a.kind === 'screen'),
    ),
  );
  protected readonly hasScreen = computed(() =>
    this.store.tiles().some((tile) => tile.kind === 'screen'),
  );
  /** More than two people: phones show two columns instead of one. */
  protected readonly crowded = computed(() => this.call.participantCount() > 2);
  /** Only the member is in the room (the camera tile count includes the member's own). */
  protected readonly alone = computed(() => this.call.participantCount() === 1);
  protected readonly micLabel = computed(() =>
    this.call.micOn() ? this.t().muteMic : this.t().unmuteMic,
  );
  protected readonly cameraLabel = computed(() =>
    this.call.cameraOn() ? this.t().stopCamera : this.t().startCamera,
  );
  protected readonly screenLabel = computed(() =>
    this.call.sharing() ? this.t().stopSharing : this.t().shareScreen,
  );

  protected kindLabel(kind: MeetingKind): string {
    return meetingKindLabel(kind, this.language());
  }

  protected statusLabel(status: MeetingStatus): string {
    return meetingStatusLabel(status, this.language());
  }

  constructor() {
    // A new room, or another organization, starts the screen again: the call of the previous one
    // is left and the preflight is read again.
    effect(() => {
      const slug = this.slug();
      const key = `${slug}|${this.organizations.currentOrgId() ?? ''}`;
      untracked(() => {
        if (!slug || key === this.loadedKey) return;
        this.loadedKey = key;
        this.panelOpen.set(false);
        this.confirmingEnd.set(false);
        this.store.load(slug);
      });
    });
  }

  protected reload(): void {
    const slug = this.slug();
    if (slug) this.store.load(slug);
  }

  protected toggleMicChoice(): void {
    this.micChoice.set(!this.micChoice());
  }

  protected toggleCameraChoice(): void {
    void this.store.setPreviewCamera(!this.store.previewCamera());
  }

  protected join(): void {
    this.store.join({ microphone: this.micChoice(), camera: this.store.previewCamera() });
  }

  protected cancelWaiting(): void {
    this.store.cancelWaiting();
  }

  protected async leave(): Promise<void> {
    await this.store.leave();
  }

  protected async copyLink(): Promise<void> {
    try {
      await navigator.clipboard.writeText(this.joinLink());
      this.notify.success(this.t().linkCopied);
    } catch {
      this.notify.error(this.t().linkFailed);
    }
  }

  protected toggleMic(): void {
    void this.call.setMicrophone(!this.call.micOn());
  }

  protected toggleCamera(): void {
    void this.call.setCamera(!this.call.cameraOn());
  }

  protected toggleScreen(): void {
    void this.call.toggleScreenShare();
  }

  protected togglePanel(): void {
    this.panelOpen.set(!this.panelOpen());
  }

  protected setLocked(locked: boolean): void {
    void this.store.setLocked(locked);
  }

  protected mute(event: { participant: MeetingParticipant; source: MeetingTrackSource }): void {
    void this.store.mute(event.participant, event.source);
  }

  protected removeParticipant(participant: MeetingParticipant): void {
    void this.store.remove(participant);
  }

  protected admit(request: MeetingLobbyRequest): void {
    void this.store.admit(request);
  }

  protected deny(request: MeetingLobbyRequest): void {
    void this.store.deny(request);
  }

  protected confirmEnd(): void {
    this.confirmingEnd.set(false);
    void this.store.endMeeting();
  }
}
