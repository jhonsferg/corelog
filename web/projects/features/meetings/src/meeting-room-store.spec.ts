import { TestBed } from '@angular/core/testing';
import {
  MeetingApiService,
  type MeetingLobbyRequest,
  type MeetingParticipant,
  type MeetingPreflight,
} from '@corelog/core';
import { of, throwError } from 'rxjs';

import { MEDIA_UNAVAILABLE_MESSAGE } from './meeting-format';
import {
  LOBBY_POLL_INTERVAL_MS,
  LOBBY_REQUESTS_POLL_INTERVAL_MS,
  MeetingRoomStore,
} from './meeting-room-store';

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
    listLobbyRequests: vi.fn(() => of([])),
    admit: vi.fn(() => of(undefined)),
    deny: vi.fn(() => of(undefined)),
    ...overrides,
  };
}

const REQUEST: MeetingLobbyRequest = {
  id: 'q1',
  displayName: 'Visita',
  createdAt: '2026-01-05T15:02:00Z',
};
const OTHER_REQUEST: MeetingLobbyRequest = {
  id: 'q2',
  displayName: 'Luis',
  createdAt: '2026-01-05T15:03:00Z',
};

function participant(role: MeetingParticipant['role']): MeetingParticipant {
  return { id: 'me', name: 'Ana', role, isGuest: false, joinedAt: null, connected: true };
}

/** Joins a room whose media call connects at once, as the signed-in member `role`. */
async function enterCall(
  store: MeetingRoomStore,
  role: MeetingParticipant['role'],
): Promise<void> {
  vi.spyOn(store.call, 'connect').mockResolvedValue(undefined);
  vi.spyOn(store.call, 'disconnect').mockResolvedValue(undefined);
  store.load('abcdefgh2345');
  store.join({ microphone: true, camera: false });
  await vi.advanceTimersByTimeAsync(0);
  expect(store.phase()).toBe('in-call');
  expect(store.myRole()).toBe(role);
}

const JOINED = {
  status: 'joined',
  wsUrl: 'wss://media.test.invalid',
  token: 'token',
  expiresAt: '2026-01-05T16:00:00Z',
  participantId: 'me',
};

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

  it('polls the lobby every few seconds while a host is in the call, and stops on leave', async () => {
    const api = apiMock({
      join: vi.fn(() => of(JOINED)),
      listParticipants: vi.fn(() => of([participant('host')])),
      listLobbyRequests: vi.fn(() => of([REQUEST])),
    });
    const store = createStore(api);
    await enterCall(store, 'host');

    expect(api.listLobbyRequests).toHaveBeenCalledWith('abcdefgh2345');
    expect(store.lobbyRequests()).toEqual([REQUEST]);

    await vi.advanceTimersByTimeAsync(LOBBY_REQUESTS_POLL_INTERVAL_MS);
    expect(api.listLobbyRequests).toHaveBeenCalledTimes(2);

    await store.leave();
    const looks = api.listLobbyRequests.mock.calls.length;
    await vi.advanceTimersByTimeAsync(LOBBY_REQUESTS_POLL_INTERVAL_MS * 3);
    expect(api.listLobbyRequests).toHaveBeenCalledTimes(looks);
    expect(store.lobbyRequests()).toEqual([]);
  });

  it('does not read the lobby for a member who is in the call without moderation rights', async () => {
    const api = apiMock({
      join: vi.fn(() => of(JOINED)),
      listParticipants: vi.fn(() => of([participant('member')])),
    });
    const store = createStore(api);
    await enterCall(store, 'member');

    await vi.advanceTimersByTimeAsync(LOBBY_REQUESTS_POLL_INTERVAL_MS * 2);
    expect(api.listLobbyRequests).not.toHaveBeenCalled();
    expect(store.lobbyRequests()).toEqual([]);
  });

  it('admits or denies a waiting request and reads the lobby again', async () => {
    let waiting: MeetingLobbyRequest[] = [REQUEST, OTHER_REQUEST];
    const api = apiMock({
      join: vi.fn(() => of(JOINED)),
      listParticipants: vi.fn(() => of([participant('cohost')])),
      listLobbyRequests: vi.fn(() => of(waiting)),
      admit: vi.fn((_slug: string, id: string) => {
        waiting = waiting.filter((item) => item.id !== id);
        return of(undefined);
      }),
      deny: vi.fn((_slug: string, id: string) => {
        waiting = waiting.filter((item) => item.id !== id);
        return of(undefined);
      }),
    });
    const store = createStore(api);
    await enterCall(store, 'cohost');
    expect(store.lobbyRequests()).toEqual([REQUEST, OTHER_REQUEST]);

    await store.admit(REQUEST);
    expect(api.admit).toHaveBeenCalledWith('abcdefgh2345', 'q1');
    expect(store.lobbyRequests()).toEqual([OTHER_REQUEST]);

    await store.deny(OTHER_REQUEST);
    expect(api.deny).toHaveBeenCalledWith('abcdefgh2345', 'q2');
    expect(store.lobbyRequests()).toEqual([]);
  });

  it('shows the error of a failed decision and keeps the room open', async () => {
    const api = apiMock({
      join: vi.fn(() => of(JOINED)),
      listParticipants: vi.fn(() => of([participant('host')])),
      listLobbyRequests: vi.fn(() => of([REQUEST])),
      admit: vi.fn(() => throwError(() => MEDIA_503)),
    });
    const store = createStore(api);
    await enterCall(store, 'host');

    await store.admit(REQUEST);

    expect(store.busy()).toBe(false);
    expect(store.actionError()).toBe(MEDIA_UNAVAILABLE_MESSAGE);
    expect(store.phase()).toBe('in-call');
    expect(store.lobbyRequests()).toEqual([REQUEST]);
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
