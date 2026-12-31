/** Video meetings of an organization (see docs/meetings.md and the /meetings routes of openapi.yaml). */

export type MeetingKind = 'instant' | 'scheduled' | 'persistent';
export type MeetingStatus = 'open' | 'locked' | 'ended' | 'expired';
export type MeetingLobbyPolicy = 'everyone_waits' | 'org_skips' | 'open';
export type MeetingGuestPolicy = 'none' | 'link' | 'invited_only';
/** Role of a participant inside a meeting. The host role is never assigned. */
export type MeetingRole = 'host' | 'cohost' | 'member' | 'guest';
/** Track of a participant that a moderator can mute. */
export type MeetingTrackSource = 'camera' | 'microphone' | 'screen_share' | 'screen_share_audio';
/** State of a lobby request, as its holder sees it. */
export type MeetingLobbyStatus = 'pending' | 'admitted' | 'denied' | 'expired' | 'cancelled';

/**
 * A room as the authenticated API returns it. The join URL is the public link of the room, built
 * by the server: it is copied as it is, never rebuilt by the client.
 */
export interface MeetingRoom {
  readonly id: string;
  readonly slug: string;
  readonly kind: MeetingKind;
  readonly title: string;
  readonly status: MeetingStatus;
  readonly joinUrl: string;
  readonly startsAt: string | null;
  readonly expiresAt: string | null;
  readonly lobbyPolicy: MeetingLobbyPolicy;
  readonly guestPolicy: MeetingGuestPolicy;
  readonly locked: boolean;
  readonly hasPasscode: boolean;
  readonly maxParticipants: number;
}

/** Body of POST /meetings. Scheduled rooms need startsAt. */
export interface CreateMeetingInput {
  readonly organizationId: string;
  readonly kind: MeetingKind;
  readonly title: string;
  /** ISO 8601 instant. */
  readonly startsAt?: string;
  readonly passcode?: string;
}

/** Public view of a room, readable by anyone with the link. It holds no participant data. */
export interface MeetingPreflight {
  readonly title: string;
  readonly kind: MeetingKind;
  readonly status: MeetingStatus;
  readonly requiresLogin: boolean;
  readonly requiresPasscode: boolean;
  readonly acceptsGuests: boolean;
  readonly lobbyRequired: boolean;
}

/** Joined: the media server URL and the token to connect with. Pending: the ticket to poll with. */
export type MeetingJoinResult =
  | {
      readonly status: 'joined';
      readonly wsUrl: string;
      readonly token: string;
      readonly expiresAt: string;
      readonly participantId: string;
    }
  | {
      readonly status: 'pending';
      readonly requestId: string;
      readonly lobbyTicket: string;
    };

/**
 * A request waiting in the lobby, as hosts and co-hosts see it. It carries no ticket: the ticket
 * stays with the person who is waiting.
 */
export interface MeetingLobbyRequest {
  readonly id: string;
  /** Account name of a member, or the name a guest gave when knocking. */
  readonly displayName: string;
  readonly createdAt: string;
}

/** A participant as moderators see it. The id is also the LiveKit identity of the participant. */
export interface MeetingParticipant {
  readonly id: string;
  readonly name: string;
  readonly role: MeetingRole;
  readonly isGuest: boolean;
  readonly joinedAt: string | null;
  readonly connected: boolean;
}
