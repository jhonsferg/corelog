import { TestBed } from '@angular/core/testing';
import { MeetingApiService, type MeetingPreflight } from '@corelog/core';
import { of, throwError } from 'rxjs';

import { MEDIA_UNAVAILABLE_MESSAGE } from './meeting-format';
import { LOBBY_POLL_INTERVAL_MS, MeetingRoomStore } from './meeting-room-store';

const PREFLIGHT: MeetingPreflight = {
  title: 'Revisión semanal',
  kind: 'instant',
  status: 'open',
  requiresLogin: true,
  requiresPasscode: false,
  acceptsGuests: false,
  lobbyRequired: true,
};

const MEDIA_503 = {
  status: 503,
  code: 'meeting.media_unavailable',
  message: 'El servicio de videollamadas no está configurado en este servidor',
  details: [],
};

function apiMock(overrides: Record<string, unknown> = {}) {
  return {
    preflight: vi.fn(() => of(PREFLIGHT)),
    join: vi.fn(() => of({ status: 'pending', requestId: 'q1', lobbyTicket: 'ticket-1' })),
    lobbyStatus: vi.fn(() => of('pending')),
    lobbyJoin: vi.fn(() => of({ status: 'pending', requestId: 'q1', lobbyTicket: 'ticket-1' })),
    cancelLobby: vi.fn(() => of(undefined)),
    listParticipants: vi.fn(() => of([])),
    mute: vi.fn(() => of(undefined)),
    ...overrides,
  };
}

function createStore(api: ReturnType<typeof apiMock>): MeetingRoomStore {
  TestBed.configureTestingModule({
    providers: [
      MeetingRoomStore,
      { provide: MeetingApiService, useValue: api as unknown as MeetingApiService },
    ],
  });
  return TestBed.inject(MeetingRoomStore);
}

describe('MeetingRoomStore', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
    vi.useRealTimers();
  });

  it('keeps a failed preflight out of the room and stores the reason', () => {
    const api = apiMock({
      preflight: vi.fn(() =>
        throwError(() => ({
          status: 404,
          code: 'meeting.not_found',
          message: 'Reunión no encontrada',
          details: [],
        })),
      ),
    });
    const store = createStore(api);

    store.load('abcdefgh2345');

    expect(store.loadStatus()).toBe('failed');
    expect(store.loadFailure()?.status).toBe(404);
    expect(store.preflight()).toBeNull();
  });

  it('waits in the lobby while the request is pending and polls the ticket', async () => {
    const api = apiMock();
    const store = createStore(api);
    store.load('abcdefgh2345');

    store.join({ microphone: true, camera: false });
    expect(store.phase()).toBe('waiting');

    await vi.advanceTimersByTimeAsync(LOBBY_POLL_INTERVAL_MS * 2);

    expect(api.lobbyStatus).toHaveBeenCalledWith('abcdefgh2345', 'ticket-1');
    expect(api.lobbyStatus).toHaveBeenCalledTimes(2);
    expect(store.phase()).toBe('waiting');
  });

  it('returns to the preview with the reason when the host denies the request', async () => {
    const api = apiMock({ lobbyStatus: vi.fn(() => of('denied')) });
    const store = createStore(api);
    store.load('abcdefgh2345');
    store.join({ microphone: true, camera: false });

    await vi.advanceTimersByTimeAsync(LOBBY_POLL_INTERVAL_MS);

    expect(store.phase()).toBe('preview');
    expect(store.joinError()).toBe('Un anfitrión ha rechazado tu entrada.');
  });

  it('explains a missing media provider in Spanish when joining', () => {
    const api = apiMock({ join: vi.fn(() => throwError(() => MEDIA_503)) });
    const store = createStore(api);
    store.load('abcdefgh2345');

    store.join({ microphone: true, camera: false });

    expect(store.phase()).toBe('preview');
    expect(store.mediaUnavailable()).toBe(true);
    expect(store.joinError()).toBe(MEDIA_UNAVAILABLE_MESSAGE);
  });

  it('keeps the room open and shows the error when a moderation action fails', async () => {
    const api = apiMock({ mute: vi.fn(() => throwError(() => MEDIA_503)) });
    const store = createStore(api);
    store.load('abcdefgh2345');

    await store.mute(
      { id: 'p2', name: 'Luis', role: 'member', isGuest: false, joinedAt: null, connected: true },
      'microphone',
    );

    expect(store.busy()).toBe(false);
    expect(store.actionError()).toBe(MEDIA_UNAVAILABLE_MESSAGE);
  });
});
