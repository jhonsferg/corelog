import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { API_URL } from '../../config/api.config';
import { SKIP_ERROR_NOTIFICATION, SKIP_LOADING } from '../../config/http-context';
import { MeetingApiService } from './meeting-api.service';

const ROOM_DTO = {
  id: 'r1',
  slug: 'abcdefgh2345',
  kind: 'scheduled',
  title: 'Revisión semanal',
  status: 'open',
  join_url: 'https://corelog.example/m/abcdefgh2345',
  starts_at: '2026-01-05T15:00:00Z',
  expires_at: null,
  lobby_policy: 'org_skips',
  guest_policy: 'link',
  locked: false,
  has_passcode: true,
  max_participants: 50,
};

describe('MeetingApiService', () => {
  let api: MeetingApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_URL, useValue: '/api' },
      ],
    });
    api = TestBed.inject(MeetingApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('lists the rooms of the organization sent in the organization header', () => {
    let rooms: unknown;
    api.listRooms('o1').subscribe((list) => (rooms = list));
    const request = http.expectOne((req) => req.url === '/api/meetings' && req.method === 'GET');
    expect(request.request.headers.get('X-Organization-ID')).toBe('o1');
    request.flush({ data: [ROOM_DTO] });
    expect(rooms).toEqual([
      expect.objectContaining({
        id: 'r1',
        slug: 'abcdefgh2345',
        kind: 'scheduled',
        joinUrl: 'https://corelog.example/m/abcdefgh2345',
        startsAt: '2026-01-05T15:00:00Z',
        expiresAt: null,
        lobbyPolicy: 'org_skips',
        guestPolicy: 'link',
        hasPasscode: true,
        maxParticipants: 50,
      }),
    ]);
  });

  it('sends only the fields that have a value when creating a room', () => {
    let created: unknown;
    api
      .createRoom({ organizationId: 'o1', kind: 'instant', title: 'Llamada rápida' })
      .subscribe((room) => (created = room));
    const request = http.expectOne({ method: 'POST', url: '/api/meetings' });
    expect(request.request.body).toEqual({
      organization_id: 'o1',
      kind: 'instant',
      title: 'Llamada rápida',
    });
    request.flush({ data: ROOM_DTO });
    expect(created).toEqual(expect.objectContaining({ slug: 'abcdefgh2345' }));
  });

  it('sends the start instant and passcode of a scheduled room', () => {
    api
      .createRoom({
        organizationId: 'o1',
        kind: 'scheduled',
        title: 'Planeación',
        startsAt: '2026-01-05T15:00:00.000Z',
        passcode: '1234',
      })
      .subscribe();
    const request = http.expectOne({ method: 'POST', url: '/api/meetings' });
    expect(request.request.body).toEqual({
      organization_id: 'o1',
      kind: 'scheduled',
      title: 'Planeación',
      starts_at: '2026-01-05T15:00:00.000Z',
      passcode: '1234',
    });
    request.flush({ data: ROOM_DTO });
  });

  it('reads the public preflight of a room without raising error toasts', () => {
    let preflight: unknown;
    api.preflight('abcdefgh2345').subscribe((value) => (preflight = value));
    const request = http.expectOne({ method: 'GET', url: '/api/meetings/abcdefgh2345' });
    expect(request.request.context.get(SKIP_ERROR_NOTIFICATION)).toBe(true);
    request.flush({
      data: {
        title: 'Revisión semanal',
        kind: 'instant',
        status: 'locked',
        requires_login: true,
        requires_passcode: false,
        accepts_guests: false,
        lobby_required: true,
      },
    });
    expect(preflight).toEqual({
      title: 'Revisión semanal',
      kind: 'instant',
      status: 'locked',
      requiresLogin: true,
      requiresPasscode: false,
      acceptsGuests: false,
      lobbyRequired: true,
    });
  });

  it('maps a joined answer to the media connection', () => {
    let result: unknown;
    api.join('abcdefgh2345').subscribe((value) => (result = value));
    const request = http.expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/join' });
    request.flush({
      data: {
        status: 'joined',
        ws_url: 'wss://media.example',
        token: 'tok',
        expires_at: '2026-01-05T16:00:00Z',
        participant_id: 'p1',
      },
    });
    expect(result).toEqual({
      status: 'joined',
      wsUrl: 'wss://media.example',
      token: 'tok',
      expiresAt: '2026-01-05T16:00:00Z',
      participantId: 'p1',
    });
  });

  it('maps a pending answer to the lobby ticket to poll with', () => {
    let result: unknown;
    api.join('abcdefgh2345').subscribe((value) => (result = value));
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/join' })
      .flush({ data: { status: 'pending', request_id: 'q1', lobby_ticket: 'ticket-1' } });
    expect(result).toEqual({ status: 'pending', requestId: 'q1', lobbyTicket: 'ticket-1' });
  });

  it('polls the lobby status with the ticket header and without toasts or the global bar', () => {
    let status: unknown;
    api.lobbyStatus('abcdefgh2345', 'ticket-1').subscribe((value) => (status = value));
    const request = http.expectOne({ method: 'GET', url: '/api/meetings/abcdefgh2345/lobby' });
    expect(request.request.headers.get('X-Lobby-Ticket')).toBe('ticket-1');
    expect(request.request.context.get(SKIP_LOADING)).toBe(true);
    expect(request.request.context.get(SKIP_ERROR_NOTIFICATION)).toBe(true);
    request.flush({ data: { status: 'admitted' } });
    expect(status).toBe('admitted');
  });

  it('lists the lobby requests for the host without tickets, in background mode', () => {
    let list: unknown;
    api.listLobbyRequests('abcdefgh2345').subscribe((value) => (list = value));
    const request = http.expectOne({
      method: 'GET',
      url: '/api/meetings/abcdefgh2345/lobby/requests',
    });
    expect(request.request.headers.has('X-Lobby-Ticket')).toBe(false);
    expect(request.request.context.get(SKIP_LOADING)).toBe(true);
    expect(request.request.context.get(SKIP_ERROR_NOTIFICATION)).toBe(true);
    request.flush({
      data: [{ id: 'q1', display_name: 'Visita', created_at: '2026-01-05T15:02:00Z' }],
    });
    expect(list).toEqual([{ id: 'q1', displayName: 'Visita', createdAt: '2026-01-05T15:02:00Z' }]);
  });

  it('exchanges an admitted ticket for the token in the body', () => {
    api.lobbyJoin('abcdefgh2345', 'ticket-1').subscribe();
    const request = http.expectOne({
      method: 'POST',
      url: '/api/meetings/abcdefgh2345/lobby/join',
    });
    expect(request.request.body).toEqual({ lobby_ticket: 'ticket-1' });
    request.flush({ data: { status: 'pending', request_id: 'q1', lobby_ticket: 'ticket-1' } });
  });

  it('cancels the lobby request with the ticket header', () => {
    api.cancelLobby('abcdefgh2345', 'ticket-1').subscribe();
    const request = http.expectOne({ method: 'DELETE', url: '/api/meetings/abcdefgh2345/lobby' });
    expect(request.request.headers.get('X-Lobby-Ticket')).toBe('ticket-1');
    request.flush(null, { status: 204, statusText: 'No Content' });
  });

  it('maps the participants of the open session', () => {
    let list: unknown;
    api.listParticipants('abcdefgh2345').subscribe((value) => (list = value));
    http.expectOne({ method: 'GET', url: '/api/meetings/abcdefgh2345/participants' }).flush({
      data: [
        {
          id: 'p1',
          name: 'Ana',
          role: 'host',
          is_guest: false,
          joined_at: '2026-01-05T15:01:00Z',
          connected: true,
        },
      ],
    });
    expect(list).toEqual([
      {
        id: 'p1',
        name: 'Ana',
        role: 'host',
        isGuest: false,
        joinedAt: '2026-01-05T15:01:00Z',
        connected: true,
      },
    ]);
  });

  it('mutes one track of a participant by its id', () => {
    api.mute('abcdefgh2345', 'p2', 'microphone').subscribe();
    const request = http.expectOne({
      method: 'POST',
      url: '/api/meetings/abcdefgh2345/participants/p2/mute',
    });
    expect(request.request.body).toEqual({ source: 'microphone' });
    request.flush(null, { status: 204, statusText: 'No Content' });
  });

  it('removes a participant, locks, unlocks, admits, denies and ends by slug', () => {
    api.removeParticipant('abcdefgh2345', 'p2').subscribe();
    http
      .expectOne({ method: 'DELETE', url: '/api/meetings/abcdefgh2345/participants/p2' })
      .flush(null, { status: 204, statusText: 'No Content' });

    api.lock('abcdefgh2345').subscribe();
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/lock' })
      .flush(null, { status: 204, statusText: 'No Content' });

    api.unlock('abcdefgh2345').subscribe();
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/unlock' })
      .flush(null, { status: 204, statusText: 'No Content' });

    api.admit('abcdefgh2345', 'q1').subscribe();
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/lobby/q1/admit' })
      .flush(null, { status: 204, statusText: 'No Content' });

    api.deny('abcdefgh2345', 'q2').subscribe();
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/lobby/q2/deny' })
      .flush(null, { status: 204, statusText: 'No Content' });

    api.end('abcdefgh2345').subscribe();
    http
      .expectOne({ method: 'POST', url: '/api/meetings/abcdefgh2345/end' })
      .flush(null, { status: 204, statusText: 'No Content' });
  });
});
