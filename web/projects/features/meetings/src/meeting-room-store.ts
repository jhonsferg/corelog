import { Injectable, OnDestroy, computed, effect, inject, signal, untracked } from '@angular/core';
import {
  type ApiError,
  asApiError,
  LanguageService,
  MeetingApiService,
  type Language,
  type MeetingJoinResult,
  type MeetingLobbyRequest,
  type MeetingLobbyStatus,
  type MeetingParticipant,
  type MeetingPreflight,
  type MeetingRole,
  type MeetingTrackSource,
} from '@corelog/core';
import {
  catchError,
  EMPTY,
  firstValueFrom,
  Observable,
  Subscription,
  switchMap,
  timer,
} from 'rxjs';

import { MEETING_CALL_MESSAGES } from './meeting-call.messages';
import { MeetingCall, type MeetingCallOptions, type MeetingTile } from './meeting-call';
import { isMediaUnavailable, isModerator, meetingErrorMessage } from './meeting-format';
import { MEETING_STORE_MESSAGES } from './meeting-room-store.messages';

/** A text stored now and read in the language the screen shows when it is read. */
type Localized = (language: Language) => string;
type StoreTexts = typeof MEETING_STORE_MESSAGES.es;

function localized(pick: (texts: StoreTexts) => string): Localized {
  return (language) => pick(MEETING_STORE_MESSAGES[language]);
}

/** The text of a failed action, in the language the screen shows when it is read. */
function errorText(error: unknown): Localized {
  return (language) => meetingErrorMessage(error, language);
}

const cameraError: Localized = (language) => MEETING_CALL_MESSAGES[language].camera;

function resolve(text: Localized | null, language: Language): string | null {
  return text ? text(language) : null;
}

/** Time between two looks at the lobby ticket while a member waits. */
export const LOBBY_POLL_INTERVAL_MS = 3000;

/** Time between two looks at the lobby requests, while a host or co-host is in the call. */
export const LOBBY_REQUESTS_POLL_INTERVAL_MS = 3000;

/** Where the member is in the screen. */
export type MeetingPhase = 'preview' | 'joining' | 'waiting' | 'in-call' | 'left' | 'ended';

/** Statuses of a lobby poll that mean the ticket will never be admitted: polling stops. */
const FATAL_STATUSES = new Set([403, 404, 409]);

function wait(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms));
}

/**
 * State of one meeting screen: the public preflight, the camera preview, the join, the lobby wait,
 * the media call and the moderation of the open session. The room page provides one instance, so
 * leaving the screen (destroy) leaves the call, stops the preview and cancels a pending lobby.
 *
 * Every answer is checked against the epoch it was asked in: after a reset, late answers of the
 * previous room are dropped.
 */
@Injectable()
export class MeetingRoomStore implements OnDestroy {
  private readonly api = inject(MeetingApiService);
  private readonly language = inject(LanguageService).language;
  readonly call = new MeetingCall(this.language);

  private slug = '';
  private epoch = 0;
  private requests = new Subscription();
  private lobbyTicket: string | null = null;
  private options: MeetingCallOptions = { microphone: true, camera: false };
  private previewToken = 0;
  private lobbyWatch: Subscription | null = null;

  private readonly preflightState = signal<MeetingPreflight | null>(null);
  private readonly loadStatusState = signal<'loading' | 'ready' | 'failed'>('loading');
  private readonly loadFailureState = signal<ApiError | null>(null);
  private readonly phaseState = signal<MeetingPhase>('preview');
  private readonly joinErrorState = signal<Localized | null>(null);
  private readonly mediaUnavailableState = signal(false);
  private readonly exitMessageState = signal<Localized | null>(null);
  private readonly lockedState = signal(false);
  private readonly busyState = signal(false);
  private readonly actionErrorState = signal<Localized | null>(null);
  private readonly participantsState = signal<readonly MeetingParticipant[]>([]);
  private readonly myParticipantIdState = signal<string | null>(null);
  private readonly previewStreamState = signal<MediaStream | null>(null);
  private readonly previewCameraState = signal(false);
  private readonly previewErrorState = signal<Localized | null>(null);
  private readonly lobbyRequestsState = signal<readonly MeetingLobbyRequest[]>([]);

  readonly preflight = this.preflightState.asReadonly();
  readonly loadStatus = this.loadStatusState.asReadonly();
  readonly loadFailure = this.loadFailureState.asReadonly();
  readonly phase = this.phaseState.asReadonly();
  readonly joinError = computed(() => resolve(this.joinErrorState(), this.language()));
  readonly mediaUnavailable = this.mediaUnavailableState.asReadonly();
  readonly exitMessage = computed(() => resolve(this.exitMessageState(), this.language()));
  readonly locked = this.lockedState.asReadonly();
  readonly busy = this.busyState.asReadonly();
  readonly actionError = computed(() => resolve(this.actionErrorState(), this.language()));
  readonly participants = this.participantsState.asReadonly();
  /** Participant id of the signed-in member in the open session. */
  readonly myParticipantId = this.myParticipantIdState.asReadonly();
  readonly previewStream = this.previewStreamState.asReadonly();
  readonly previewCamera = this.previewCameraState.asReadonly();
  readonly previewError = computed(() => resolve(this.previewErrorState(), this.language()));
  /** Requests waiting in the lobby, oldest first. Filled only for a host or co-host in the call. */
  readonly lobbyRequests = this.lobbyRequestsState.asReadonly();
  /** Role of the signed-in member in the open session; null until the participant list answers. */
  readonly myRole = computed<MeetingRole | null>(() => {
    const id = this.myParticipantIdState();
    return this.participantsState().find((item) => item.id === id)?.role ?? null;
  });
  readonly tiles = computed<readonly MeetingTile[]>(() => this.call.tiles());

  constructor() {
    // The server closed the call while the member was in it: the screen says so and stops.
    effect(() => {
      const state = this.call.state();
      untracked(() => {
        if (state === 'closed' && this.phase() === 'in-call') {
          this.epoch++;
          this.exitMessageState.set(localized((texts) => texts.callClosed));
          this.phaseState.set('ended');
          this.stopLobbyWatch();
        }
      });
    });
    // A participant joined or left: the moderation list is read again.
    effect(() => {
      this.call.participantCount();
      untracked(() => {
        if (this.phase() === 'in-call') this.refreshParticipants();
      });
    });
  }

  ngOnDestroy(): void {
    this.reset();
  }

  /** Reads the public preflight of the room. Called by the page on start and on organization change. */
  load(slug: string): void {
    this.reset();
    this.slug = slug;
    const epoch = this.epoch;
    this.loadStatusState.set('loading');
    this.track(
      this.api.preflight(slug).subscribe({
        next: (preflight) => {
          if (epoch !== this.epoch) return;
          this.preflightState.set(preflight);
          this.lockedState.set(preflight.status === 'locked');
          this.loadStatusState.set('ready');
        },
        error: (error: unknown) => {
          if (epoch !== this.epoch) return;
          this.loadFailureState.set(asApiError(error));
          this.loadStatusState.set('failed');
        },
      }),
    );
  }

  /** Turns the camera of the preview on or off. The preview never keeps a camera it does not show. */
  async setPreviewCamera(on: boolean): Promise<void> {
    this.previewCameraState.set(on);
    this.previewErrorState.set(null);
    await this.startPreview();
  }

  /** Stops the preview camera. Called before joining, and when the screen goes away. */
  stopPreview(): void {
    this.previewToken++;
    const stream = this.previewStreamState();
    this.previewStreamState.set(null);
    stream?.getTracks().forEach((track) => track.stop());
  }

  /**
   * Asks to join with the choice made in the preview. An admitted-by-policy member connects at once;
   * everyone else waits in the lobby.
   */
  join(options: MeetingCallOptions): void {
    if (this.phase() !== 'preview' || this.loadStatus() !== 'ready') return;
    this.options = options;
    this.joinErrorState.set(null);
    this.mediaUnavailableState.set(false);
    this.stopPreview();
    this.phaseState.set('joining');
    const epoch = this.epoch;
    this.track(
      this.api.join(this.slug).subscribe({
        next: (result) => {
          if (epoch !== this.epoch) return;
          this.onJoinResult(result, epoch);
        },
        error: (error: unknown) => {
          if (epoch !== this.epoch) return;
          this.showJoinError(error);
        },
      }),
    );
  }

  /** The waiting member gives up the lobby request. */
  cancelWaiting(): void {
    const ticket = this.lobbyTicket;
    this.epoch++;
    this.lobbyTicket = null;
    this.phaseState.set('preview');
    if (ticket) {
      this.track(this.api.cancelLobby(this.slug, ticket).subscribe({ error: () => undefined }));
    }
  }

  /** Leaves the call. The devices are released before the screen changes. */
  async leave(): Promise<void> {
    this.epoch++;
    this.requests.unsubscribe();
    this.requests = new Subscription();
    this.stopLobbyWatch();
    this.lobbyTicket = null;
    this.phaseState.set('left');
    this.exitMessageState.set(localized((texts) => texts.left));
    await this.call.disconnect();
    this.participantsState.set([]);
  }

  /** Host only: ends the meeting for everyone. */
  async endMeeting(): Promise<void> {
    if (this.busy()) return;
    this.busyState.set(true);
    this.actionErrorState.set(null);
    try {
      await firstValueFrom(this.api.end(this.slug));
      this.epoch++;
      this.phaseState.set('ended');
      this.exitMessageState.set(localized((texts) => texts.endedByYou));
      this.stopLobbyWatch();
      await this.call.disconnect();
      this.participantsState.set([]);
    } catch (error) {
      this.actionErrorState.set(errorText(error));
    } finally {
      this.busyState.set(false);
    }
  }

  /** Host or co-host: locks or unlocks the room for new entries. */
  async setLocked(locked: boolean): Promise<void> {
    await this.moderate(
      () => (locked ? this.api.lock(this.slug) : this.api.unlock(this.slug)),
      () => this.lockedState.set(locked),
    );
  }

  /** Host or co-host: mutes one track of a participant. */
  async mute(participant: MeetingParticipant, source: MeetingTrackSource): Promise<void> {
    await this.moderate(() => this.api.mute(this.slug, participant.id, source));
  }

  /** Host or co-host: removes a participant from the meeting. */
  async remove(participant: MeetingParticipant): Promise<void> {
    await this.moderate(
      () => this.api.removeParticipant(this.slug, participant.id),
      () => this.refreshParticipants(),
    );
  }

  /** Reads the participants of the open session. A failure keeps the last list. */
  refreshParticipants(): void {
    const epoch = this.epoch;
    this.track(
      this.api.listParticipants(this.slug).subscribe({
        next: (list) => {
          if (epoch !== this.epoch) return;
          this.participantsState.set(list);
          this.syncLobbyWatch();
        },
        error: () => undefined,
      }),
    );
  }

  /** Host or co-host: admits a request waiting in the lobby. */
  async admit(request: MeetingLobbyRequest): Promise<void> {
    await this.decide(request, () => this.api.admit(this.slug, request.id));
  }

  /** Host or co-host: denies a request waiting in the lobby. */
  async deny(request: MeetingLobbyRequest): Promise<void> {
    await this.decide(request, () => this.api.deny(this.slug, request.id));
  }

  /** Reads the requests waiting in the lobby once. A failure keeps the last list. */
  refreshLobbyRequests(): void {
    const epoch = this.epoch;
    this.track(
      this.api
        .listLobbyRequests(this.slug)
        .pipe(catchError(() => EMPTY))
        .subscribe((list) => {
          if (epoch === this.epoch) this.lobbyRequestsState.set(list);
        }),
    );
  }

  /** Clears the message of the last failed moderation action. */
  dismissActionError(): void {
    this.actionErrorState.set(null);
  }

  /** Drops everything of the room: the call, the preview, the requests and a pending lobby ticket. */
  private reset(): void {
    this.epoch++;
    this.requests.unsubscribe();
    this.requests = new Subscription();
    this.stopPreview();
    this.stopLobbyWatch();
    const ticket = this.lobbyTicket;
    this.lobbyTicket = null;
    if (ticket && this.slug && this.phase() === 'waiting') {
      this.track(this.api.cancelLobby(this.slug, ticket).subscribe({ error: () => undefined }));
    }
    this.phaseState.set('preview');
    this.joinErrorState.set(null);
    this.mediaUnavailableState.set(false);
    this.exitMessageState.set(null);
    this.actionErrorState.set(null);
    this.participantsState.set([]);
    this.myParticipantIdState.set(null);
    this.preflightState.set(null);
    this.loadFailureState.set(null);
    void this.call.disconnect();
  }

  /** Polls the lobby while the member is in the call and may moderate; stops otherwise. */
  private syncLobbyWatch(): void {
    if (this.phase() === 'in-call' && isModerator(this.myRole())) {
      this.startLobbyWatch();
    } else {
      this.stopLobbyWatch();
    }
  }

  private startLobbyWatch(): void {
    if (this.lobbyWatch) return;
    const slug = this.slug;
    this.lobbyWatch = timer(0, LOBBY_REQUESTS_POLL_INTERVAL_MS)
      .pipe(switchMap(() => this.api.listLobbyRequests(slug).pipe(catchError(() => EMPTY))))
      .subscribe((list) => this.lobbyRequestsState.set(list));
  }

  private stopLobbyWatch(): void {
    this.lobbyWatch?.unsubscribe();
    this.lobbyWatch = null;
    this.lobbyRequestsState.set([]);
  }

  /** Runs a moderation action on a lobby request, then reads the lobby again. */
  private async decide(
    request: MeetingLobbyRequest,
    action: () => Observable<void>,
  ): Promise<void> {
    await this.moderate(action, () =>
      this.lobbyRequestsState.update((list) => list.filter((item) => item.id !== request.id)),
    );
    this.refreshLobbyRequests();
  }

  private onJoinResult(result: MeetingJoinResult, epoch: number): void {
    if (result.status === 'pending') {
      this.startWaiting(result.lobbyTicket, epoch);
      return;
    }
    void this.enter(result.wsUrl, result.token, result.participantId, epoch);
  }

  /** Connects the media call. The caller has already left the waiting state (see pollLobby). */
  private async enter(
    wsUrl: string,
    token: string,
    participantId: string,
    epoch: number,
  ): Promise<void> {
    this.lobbyTicket = null;
    this.phaseState.set('joining');
    this.myParticipantIdState.set(participantId);
    try {
      await this.call.connect(wsUrl, token, this.options);
    } catch (error) {
      if (epoch !== this.epoch) return;
      this.phaseState.set('preview');
      this.showJoinError(error);
      return;
    }
    if (epoch !== this.epoch) return;
    this.phaseState.set('in-call');
    this.syncLobbyWatch();
    this.refreshParticipants();
  }

  private startWaiting(ticket: string, epoch: number): void {
    this.lobbyTicket = ticket;
    this.phaseState.set('waiting');
    void this.pollLobby(epoch);
  }

  /** Looks at the lobby ticket until the member is admitted, refused or gone. */
  private async pollLobby(epoch: number): Promise<void> {
    while (epoch === this.epoch && this.phase() === 'waiting' && this.lobbyTicket) {
      await wait(LOBBY_POLL_INTERVAL_MS);
      if (epoch !== this.epoch || !this.lobbyTicket) return;
      const ticket = this.lobbyTicket;
      try {
        const status = await firstValueFrom(this.api.lobbyStatus(this.slug, ticket));
        if (epoch !== this.epoch) return;
        if (status === 'pending') continue;
        if (status === 'admitted') {
          const result = await firstValueFrom(this.api.lobbyJoin(this.slug, ticket));
          if (epoch !== this.epoch) return;
          if (result.status === 'joined') {
            await this.enter(result.wsUrl, result.token, result.participantId, epoch);
            return;
          }
          continue;
        }
        this.finishWaiting(localized((texts) => texts.lobby[status]));
        return;
      } catch (error) {
        if (epoch !== this.epoch) return;
        if (FATAL_STATUSES.has(asApiError(error).status)) {
          this.finishWaiting(errorText(error));
          return;
        }
        // Any other failure is treated as a blip: the next look tries again.
      }
    }
  }

  /** The lobby refused or lost the member: back to the preview with the reason. */
  private finishWaiting(message: Localized): void {
    this.epoch++;
    this.lobbyTicket = null;
    this.phaseState.set('preview');
    this.joinErrorState.set(message);
  }

  private showJoinError(error: unknown): void {
    this.phaseState.set('preview');
    this.joinErrorState.set(errorText(error));
    this.mediaUnavailableState.set(isMediaUnavailable(error));
  }

  private async startPreview(): Promise<void> {
    this.stopPreview();
    if (!this.previewCameraState()) return;
    const token = this.previewToken;
    const devices = typeof navigator !== 'undefined' ? navigator.mediaDevices : undefined;
    if (!devices?.getUserMedia) {
      this.previewCameraState.set(false);
      this.previewErrorState.set(cameraError);
      return;
    }
    try {
      const stream = await devices.getUserMedia({ video: true });
      if (token !== this.previewToken) {
        stream.getTracks().forEach((track) => track.stop());
        return;
      }
      this.previewStreamState.set(stream);
    } catch {
      if (token !== this.previewToken) return;
      this.previewCameraState.set(false);
      this.previewErrorState.set(cameraError);
    }
  }

  private async moderate(action: () => Observable<void>, onDone?: () => void): Promise<void> {
    if (this.busy()) return;
    this.busyState.set(true);
    this.actionErrorState.set(null);
    try {
      await firstValueFrom(action());
      onDone?.();
    } catch (error) {
      this.actionErrorState.set(errorText(error));
    } finally {
      this.busyState.set(false);
    }
  }

  private track(subscription: Subscription): void {
    this.requests.add(subscription);
  }
}
