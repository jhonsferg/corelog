import { signal, computed, type Signal } from '@angular/core';
import type { Language } from '@corelog/core';
import type { Participant, Room, Track, TrackPublication } from 'livekit-client';

import { MEETING_CALL_MESSAGES } from './meeting-call.messages';

/** State of the media connection of the signed-in member. */
export type MeetingCallState = 'idle' | 'connecting' | 'connected' | 'reconnecting' | 'closed';

/** One video square of the grid: a camera or a shared screen of one participant. */
export interface MeetingTile {
  readonly id: string;
  /** LiveKit identity, which is the participant id of the meeting. */
  readonly identity: string;
  readonly name: string;
  readonly isLocal: boolean;
  readonly kind: 'camera' | 'screen';
  readonly video: Track | null;
  /** Remote audio only: the local participant never hears itself. */
  readonly audio: Track | null;
  readonly cameraOn: boolean;
  readonly micOn: boolean;
  readonly speaking: boolean;
}

export interface MeetingCallOptions {
  readonly microphone: boolean;
  readonly camera: boolean;
}

/** A media problem: one of the known texts, or a text the browser or the library gave. */
type MeetingCallFault = 'mic' | 'camera' | 'screen' | 'connect' | { readonly text: string };

/**
 * Media connection of one meeting, over livekit-client. The library is imported when the call
 * starts, so it is loaded only by the room screen. The call owns the room and every local track:
 * disconnect() stops them, so the camera and the microphone are released when the member leaves.
 *
 * It holds no HTTP state: the room store asks the API for tokens and moderation and hands the
 * token here.
 */
export class MeetingCall {
  private room: Room | null = null;
  private lk: typeof import('livekit-client') | null = null;
  /** Bumped on every connect and disconnect, so a connect that finishes late is undone. */
  private generation = 0;
  private leaving = false;
  private speakers = new Set<string>();

  private readonly stateSignal = signal<MeetingCallState>('idle');
  private readonly tilesSignal = signal<readonly MeetingTile[]>([]);
  private readonly micOnSignal = signal(false);
  private readonly cameraOnSignal = signal(false);
  private readonly sharingSignal = signal(false);
  private readonly errorSignal = signal<MeetingCallFault | null>(null);

  /** The language the texts of this call are shown in. */
  constructor(private readonly language: Signal<Language> = signal<Language>('es')) {}

  readonly state: Signal<MeetingCallState> = this.stateSignal.asReadonly();
  readonly tiles: Signal<readonly MeetingTile[]> = this.tilesSignal.asReadonly();
  readonly micOn: Signal<boolean> = this.micOnSignal.asReadonly();
  readonly cameraOn: Signal<boolean> = this.cameraOnSignal.asReadonly();
  readonly sharing: Signal<boolean> = this.sharingSignal.asReadonly();
  /** Last media problem, in the current language. Cleared by the next successful action. */
  readonly error: Signal<string | null> = computed(() => {
    const fault = this.errorSignal();
    if (fault === null) return null;
    const texts = MEETING_CALL_MESSAGES[this.language()];
    return typeof fault === 'string' ? texts[fault] : fault.text;
  });
  readonly participantCount = computed(
    () => this.tilesSignal().filter((t) => t.kind === 'camera').length,
  );

  /**
   * Connects to the media server and turns on the devices the member asked for. A device that
   * fails leaves the call connected and sets the error, so the member can still see the others.
   * Rejects only when the connection itself fails.
   */
  async connect(wsUrl: string, token: string, options: MeetingCallOptions): Promise<void> {
    await this.disconnect();
    const generation = ++this.generation;
    this.leaving = false;
    this.errorSignal.set(null);
    this.stateSignal.set('connecting');

    const lk = await import('livekit-client');
    if (generation !== this.generation) return;
    this.lk = lk;

    const room = new lk.Room({ adaptiveStream: true, dynacast: true });
    this.room = room;
    this.listen(room, lk, generation);

    try {
      await room.connect(wsUrl, token);
    } catch {
      if (generation === this.generation) {
        await this.disconnect();
        this.errorSignal.set('connect');
      }
      throw new Error(MEETING_CALL_MESSAGES[this.language()].connect);
    }
    if (generation !== this.generation) {
      await room.disconnect(true);
      return;
    }
    this.stateSignal.set('connected');

    if (options.microphone) await this.setMicrophone(true);
    if (options.camera) await this.setCamera(true);
    this.rebuild();
  }

  /** Turns the microphone on or off. A denied device sets the error and keeps the call. */
  async setMicrophone(on: boolean): Promise<void> {
    const local = this.room?.localParticipant;
    if (!local) return;
    try {
      await local.setMicrophoneEnabled(on);
      this.errorSignal.set(null);
    } catch {
      this.errorSignal.set('mic');
    }
    this.micOnSignal.set(local.isMicrophoneEnabled);
    this.rebuild();
  }

  /** Turns the camera on or off. A denied device sets the error and keeps the call. */
  async setCamera(on: boolean): Promise<void> {
    const local = this.room?.localParticipant;
    if (!local) return;
    try {
      await local.setCameraEnabled(on);
      this.errorSignal.set(null);
    } catch {
      this.errorSignal.set('camera');
    }
    this.cameraOnSignal.set(local.isCameraEnabled);
    this.rebuild();
  }

  /** Starts or stops sharing the screen. Cancelling the browser picker is not an error. */
  async toggleScreenShare(): Promise<void> {
    const local = this.room?.localParticipant;
    if (!local) return;
    const next = !this.sharingSignal();
    try {
      await local.setScreenShareEnabled(next);
      this.errorSignal.set(null);
    } catch (error) {
      if (!this.isCancelled(error)) {
        this.errorSignal.set('screen');
      }
    }
    this.sharingSignal.set(local.isScreenShareEnabled);
    this.rebuild();
  }

  /**
   * Leaves the room and stops every local track. Safe to call more than once, and while a connect
   * is still running: that connect then ends without joining.
   */
  async disconnect(): Promise<void> {
    this.generation++;
    this.leaving = true;
    const room = this.room;
    this.room = null;
    this.speakers.clear();
    if (room) {
      room.removeAllListeners();
      await room.disconnect(true);
    }
    this.clearState();
    this.stateSignal.set('idle');
  }

  private listen(room: Room, lk: typeof import('livekit-client'), generation: number): void {
    const { RoomEvent } = lk;
    const refresh = () => {
      if (generation === this.generation) this.rebuild();
    };
    room.on(RoomEvent.ParticipantConnected, refresh);
    room.on(RoomEvent.ParticipantDisconnected, refresh);
    room.on(RoomEvent.TrackSubscribed, refresh);
    room.on(RoomEvent.TrackUnsubscribed, refresh);
    room.on(RoomEvent.TrackMuted, refresh);
    room.on(RoomEvent.TrackUnmuted, refresh);
    room.on(RoomEvent.LocalTrackPublished, refresh);
    room.on(RoomEvent.LocalTrackUnpublished, refresh);
    room.on(RoomEvent.ActiveSpeakersChanged, (speakers: Participant[]) => {
      if (generation !== this.generation) return;
      this.speakers = new Set(speakers.map((speaker) => speaker.identity));
      this.rebuild();
    });
    room.on(RoomEvent.ConnectionStateChanged, (state) => {
      if (generation !== this.generation) return;
      const { ConnectionState } = lk;
      if (state === ConnectionState.Reconnecting || state === ConnectionState.SignalReconnecting) {
        this.stateSignal.set('reconnecting');
      } else if (state === ConnectionState.Connected) {
        this.stateSignal.set('connected');
      }
    });
    room.on(RoomEvent.Disconnected, () => {
      if (generation !== this.generation || this.leaving) return;
      // The server closed the call (the host ended it or removed the member): release the devices.
      this.generation++;
      this.room = null;
      room.removeAllListeners();
      void room.disconnect(true);
      this.clearState();
      this.stateSignal.set('closed');
    });
    room.on(RoomEvent.MediaDevicesError, (error: Error) => {
      if (generation !== this.generation) return;
      this.errorSignal.set(error.message ? { text: error.message } : 'mic');
    });
  }

  private rebuild(): void {
    const room = this.room;
    const lk = this.lk;
    if (!room || !lk) {
      this.tilesSignal.set([]);
      return;
    }
    const local = room.localParticipant;
    const remotes = Array.from(room.remoteParticipants.values());
    const tiles: MeetingTile[] = [];
    for (const participant of [local, ...remotes]) {
      const isLocal = participant === local;
      const camera = participant.getTrackPublication(lk.Track.Source.Camera);
      const microphone = participant.getTrackPublication(lk.Track.Source.Microphone);
      const screen = participant.getTrackPublication(lk.Track.Source.ScreenShare);
      const screenAudio = participant.getTrackPublication(lk.Track.Source.ScreenShareAudio);
      const name = participant.name || participant.identity;
      const speaking = this.speakers.has(participant.identity);

      tiles.push({
        id: `${participant.identity}:camera`,
        identity: participant.identity,
        name,
        isLocal,
        kind: 'camera',
        video: liveTrack(camera),
        audio: isLocal ? null : liveTrack(microphone),
        cameraOn: isLive(camera),
        micOn: isLive(microphone),
        speaking,
      });
      if (screen) {
        tiles.push({
          id: `${participant.identity}:screen`,
          identity: participant.identity,
          name,
          isLocal,
          kind: 'screen',
          video: liveTrack(screen),
          audio: isLocal ? null : liveTrack(screenAudio),
          cameraOn: isLive(screen),
          micOn: isLive(screenAudio),
          speaking,
        });
      }
    }
    this.tilesSignal.set(tiles);
    this.micOnSignal.set(local.isMicrophoneEnabled);
    this.cameraOnSignal.set(local.isCameraEnabled);
    this.sharingSignal.set(local.isScreenShareEnabled);
  }

  /** Drops the grid and the device flags; the room itself is already closed. */
  private clearState(): void {
    this.tilesSignal.set([]);
    this.micOnSignal.set(false);
    this.cameraOnSignal.set(false);
    this.sharingSignal.set(false);
  }

  private isCancelled(error: unknown): boolean {
    return (
      error instanceof Error && (error.name === 'NotAllowedError' || error.name === 'AbortError')
    );
  }
}

/** The track of a publication while it is subscribed and not muted, otherwise null. */
function liveTrack(publication: TrackPublication | undefined): Track | null {
  return publication?.track && !publication.isMuted ? publication.track : null;
}

function isLive(publication: TrackPublication | undefined): boolean {
  return publication !== undefined && !publication.isMuted;
}
