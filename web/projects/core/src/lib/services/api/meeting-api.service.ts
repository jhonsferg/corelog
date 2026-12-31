import { HttpClient, HttpHeaders } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import { ORGANIZATION_HEADER } from '../../interceptors/org-scope.interceptor';
import type {
  CreateMeetingInput,
  MeetingJoinResult,
  MeetingLobbyRequest,
  MeetingLobbyStatus,
  MeetingParticipant,
  MeetingPreflight,
  MeetingRole,
  MeetingRoom,
  MeetingTrackSource,
} from '../../models/meeting.model';
import { backgroundRequest, silentRequest } from '../../utils/silent-request';

/** Header that carries the lobby ticket of a waiting guest or member. */
export const LOBBY_TICKET_HEADER = 'X-Lobby-Ticket';

interface MeetingRoomDto {
  readonly id: string;
  readonly slug: string;
  readonly kind: MeetingRoom['kind'];
  readonly title: string;
  readonly status: MeetingRoom['status'];
  readonly join_url: string;
  readonly starts_at?: string | null;
  readonly expires_at?: string | null;
  readonly lobby_policy: MeetingRoom['lobbyPolicy'];
  readonly guest_policy: MeetingRoom['guestPolicy'];
  readonly locked: boolean;
  readonly has_passcode: boolean;
  readonly max_participants: number;
}

interface MeetingPreflightDto {
  readonly title: string;
  readonly kind: MeetingPreflight['kind'];
  readonly status: MeetingPreflight['status'];
  readonly requires_login: boolean;
  readonly requires_passcode: boolean;
  readonly accepts_guests: boolean;
  readonly lobby_required: boolean;
}

interface JoinResultDto {
  readonly status: 'joined' | 'pending';
  readonly request_id?: string;
  readonly lobby_ticket?: string;
  readonly ws_url?: string;
  readonly token?: string;
  readonly expires_at?: string;
  readonly participant_id?: string;
}

interface ParticipantDto {
  readonly id: string;
  readonly name: string;
  readonly role: MeetingRole;
  readonly is_guest: boolean;
  readonly joined_at?: string | null;
  readonly connected: boolean;
}

function toRoom(dto: MeetingRoomDto): MeetingRoom {
  return {
    id: dto.id,
    slug: dto.slug,
    kind: dto.kind,
    title: dto.title,
    status: dto.status,
    joinUrl: dto.join_url,
    startsAt: dto.starts_at ?? null,
    expiresAt: dto.expires_at ?? null,
    lobbyPolicy: dto.lobby_policy,
    guestPolicy: dto.guest_policy,
    locked: dto.locked,
    hasPasscode: dto.has_passcode,
    maxParticipants: dto.max_participants,
  };
}

function toPreflight(dto: MeetingPreflightDto): MeetingPreflight {
  return {
    title: dto.title,
    kind: dto.kind,
    status: dto.status,
    requiresLogin: dto.requires_login,
    requiresPasscode: dto.requires_passcode,
    acceptsGuests: dto.accepts_guests,
    lobbyRequired: dto.lobby_required,
  };
}

function toJoinResult(dto: JoinResultDto): MeetingJoinResult {
  if (dto.status === 'pending') {
    return {
      status: 'pending',
      requestId: dto.request_id ?? '',
      lobbyTicket: dto.lobby_ticket ?? '',
    };
  }
  return {
    status: 'joined',
    wsUrl: dto.ws_url ?? '',
    token: dto.token ?? '',
    expiresAt: dto.expires_at ?? '',
    participantId: dto.participant_id ?? '',
  };
}

interface LobbyRequestDto {
  readonly id: string;
  readonly display_name: string;
  readonly created_at: string;
}

function toLobbyRequest(dto: LobbyRequestDto): MeetingLobbyRequest {
  return { id: dto.id, displayName: dto.display_name, createdAt: dto.created_at };
}

function toParticipant(dto: ParticipantDto): MeetingParticipant {
  return {
    id: dto.id,
    name: dto.name,
    role: dto.role,
    isGuest: dto.is_guest,
    joinedAt: dto.joined_at ?? null,
    connected: dto.connected,
  };
}

/**
 * Video meetings of the active organization (see docs/meetings.md). Calls that act on a room
 * name it by slug; the active organization travels in the X-Organization-ID header added by the
 * org-scope interceptor. Failures are returned to the caller, which shows them.
 */
@Injectable({ providedIn: 'root' })
export class MeetingApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = `${inject(API_URL)}/meetings`;

  /** Rooms of an organization, newest first. */
  listRooms(organizationId: string): Observable<MeetingRoom[]> {
    const headers = new HttpHeaders({ [ORGANIZATION_HEADER]: organizationId });
    return this.http
      .get<{ data: MeetingRoomDto[] }>(this.baseUrl, { headers, context: silentRequest() })
      .pipe(map((response) => (response.data ?? []).map(toRoom)));
  }

  /** Creates an instant, scheduled or persistent room. */
  createRoom(input: CreateMeetingInput): Observable<MeetingRoom> {
    const body = {
      organization_id: input.organizationId,
      kind: input.kind,
      title: input.title,
      ...(input.startsAt ? { starts_at: input.startsAt } : {}),
      ...(input.passcode ? { passcode: input.passcode } : {}),
    };
    return this.http
      .post<{ data: MeetingRoomDto }>(this.baseUrl, body, { context: silentRequest() })
      .pipe(map((response) => toRoom(response.data)));
  }

  /** Public view of a room by its slug. Carries no participant data. */
  preflight(slug: string): Observable<MeetingPreflight> {
    return this.http
      .get<{ data: MeetingPreflightDto }>(`${this.baseUrl}/${slug}`, {
        context: silentRequest(),
      })
      .pipe(map((response) => toPreflight(response.data)));
  }

  /**
   * Asks to join as the signed-in member. The result is joined (with the media token) or pending
   * (with a lobby ticket to poll with), depending on the lobby policy.
   */
  join(slug: string): Observable<MeetingJoinResult> {
    return this.http
      .post<{ data: JoinResultDto }>(`${this.baseUrl}/${slug}/join`, null, {
        context: silentRequest(),
      })
      .pipe(map((response) => toJoinResult(response.data)));
  }

  /** Status of a lobby request. Only the holder of the ticket can read it. Used by polling. */
  lobbyStatus(slug: string, lobbyTicket: string): Observable<MeetingLobbyStatus> {
    const headers = new HttpHeaders({ [LOBBY_TICKET_HEADER]: lobbyTicket });
    return this.http
      .get<{ data: { status: MeetingLobbyStatus } }>(`${this.baseUrl}/${slug}/lobby`, {
        headers,
        context: backgroundRequest(),
      })
      .pipe(map((response) => response.data.status));
  }

  /** Leaves the lobby. Cancelling twice is harmless. */
  cancelLobby(slug: string, lobbyTicket: string): Observable<void> {
    const headers = new HttpHeaders({ [LOBBY_TICKET_HEADER]: lobbyTicket });
    return this.http.delete<void>(`${this.baseUrl}/${slug}/lobby`, {
      headers,
      context: silentRequest(),
    });
  }

  /** Exchanges an admitted, unspent ticket for the media token. A pending ticket answers pending. */
  lobbyJoin(slug: string, lobbyTicket: string): Observable<MeetingJoinResult> {
    return this.http
      .post<{ data: JoinResultDto }>(
        `${this.baseUrl}/${slug}/lobby/join`,
        { lobby_ticket: lobbyTicket },
        { context: backgroundRequest() },
      )
      .pipe(map((response) => toJoinResult(response.data)));
  }

  /** Participants of the open session. Empty when nobody is in the meeting. */
  listParticipants(slug: string): Observable<MeetingParticipant[]> {
    return this.http
      .get<{ data: ParticipantDto[] }>(`${this.baseUrl}/${slug}/participants`, {
        context: silentRequest(),
      })
      .pipe(map((response) => (response.data ?? []).map(toParticipant)));
  }

  /** Host or co-host: mutes one track of a participant. */
  mute(slug: string, participantId: string, source: MeetingTrackSource): Observable<void> {
    return this.http.post<void>(
      `${this.baseUrl}/${slug}/participants/${participantId}/mute`,
      { source },
      { context: silentRequest() },
    );
  }

  /** Host or co-host: removes a participant from the meeting. */
  removeParticipant(slug: string, participantId: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/${slug}/participants/${participantId}`, {
      context: silentRequest(),
    });
  }

  /**
   * Host or co-host: the requests waiting in the lobby, oldest first. Used by polling, so a failure
   * raises no toast and no global bar.
   */
  listLobbyRequests(slug: string): Observable<MeetingLobbyRequest[]> {
    return this.http
      .get<{ data: LobbyRequestDto[] }>(`${this.baseUrl}/${slug}/lobby/requests`, {
        context: backgroundRequest(),
      })
      .pipe(map((response) => (response.data ?? []).map(toLobbyRequest)));
  }

  /** Host or co-host: admits a pending lobby request. */
  admit(slug: string, requestId: string): Observable<void> {
    return this.http.post<void>(`${this.baseUrl}/${slug}/lobby/${requestId}/admit`, null, {
      context: silentRequest(),
    });
  }

  /** Host or co-host: denies a pending lobby request. */
  deny(slug: string, requestId: string): Observable<void> {
    return this.http.post<void>(`${this.baseUrl}/${slug}/lobby/${requestId}/deny`, null, {
      context: silentRequest(),
    });
  }

  /** Host or co-host: locks the room, which refuses new entries of non-moderators. */
  lock(slug: string): Observable<void> {
    return this.http.post<void>(`${this.baseUrl}/${slug}/lock`, null, {
      context: silentRequest(),
    });
  }

  /** Host or co-host: unlocks the room. */
  unlock(slug: string): Observable<void> {
    return this.http.post<void>(`${this.baseUrl}/${slug}/unlock`, null, {
      context: silentRequest(),
    });
  }

  /** Host only: ends the meeting for everyone. */
  end(slug: string): Observable<void> {
    return this.http.post<void>(`${this.baseUrl}/${slug}/end`, null, {
      context: silentRequest(),
    });
  }
}
