-- Meeting module: rooms, sessions, participants, invitations and lobby requests (modules/meeting).

-- Meeting rooms. A room is the durable identity of a meeting: instant, scheduled or persistent. The media server
-- room is created lazily on the first join and named after the room id.
-- Slugs are 12 characters from the RFC 4648 base32 alphabet in lower case, unique case-insensitively.

CREATE TABLE IF NOT EXISTS meeting_rooms (
    id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id        UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    slug                   TEXT NOT NULL CHECK (slug ~ '^[a-z2-7]{12}$'),
    kind                   TEXT NOT NULL CHECK (kind IN ('instant', 'scheduled', 'persistent')),
    title                  VARCHAR(200) NOT NULL CHECK (char_length(btrim(title)) > 0),
    owner_id               UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    calendar_event_id      UUID NULL REFERENCES calendar_events (id) ON DELETE SET NULL,
    project_id             UUID NULL REFERENCES projects (id) ON DELETE SET NULL,
    lobby_policy           TEXT NOT NULL DEFAULT 'org_skips'
                               CHECK (lobby_policy IN ('everyone_waits', 'org_skips', 'open')),
    guest_policy           TEXT NOT NULL DEFAULT 'link' CHECK (guest_policy IN ('none', 'link', 'invited_only')),
    passcode_hash          TEXT NULL,
    passcode_failures      INTEGER NOT NULL DEFAULT 0 CHECK (passcode_failures >= 0),
    passcode_locked_until  TIMESTAMPTZ NULL,
    locked                 BOOLEAN NOT NULL DEFAULT FALSE,
    max_participants       INTEGER NOT NULL DEFAULT 50 CHECK (max_participants > 0),
    starts_at              TIMESTAMPTZ NULL,
    expires_at             TIMESTAMPTZ NULL,
    ended_at               TIMESTAMPTZ NULL,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT meeting_rooms_schedule_check CHECK (expires_at IS NULL OR starts_at IS NULL OR expires_at >= starts_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_meeting_rooms_slug ON meeting_rooms (lower(slug));
CREATE INDEX IF NOT EXISTS idx_meeting_rooms_org ON meeting_rooms (organization_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_meeting_rooms_owner ON meeting_rooms (owner_id);
CREATE INDEX IF NOT EXISTS idx_meeting_rooms_calendar_event ON meeting_rooms (calendar_event_id)
    WHERE calendar_event_id IS NOT NULL;

-- A session is one continuous period with at least one participant. At most one session per room is open.
-- A participant row is created when a token is issued for an admitted person; joined_at and left_at are completed
-- from the LiveKit webhook. The participant id is the LiveKit identity of the connection.

CREATE TABLE IF NOT EXISTS meeting_sessions (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id            UUID NOT NULL REFERENCES meeting_rooms (id) ON DELETE CASCADE,
    started_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    ended_at           TIMESTAMPTZ NULL,
    started_by         UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    end_reason         TEXT NULL CHECK (end_reason IN ('ended_by_host', 'empty', 'expired')),
    peak_participants  INTEGER NOT NULL DEFAULT 0 CHECK (peak_participants >= 0),
    CONSTRAINT meeting_sessions_end_check CHECK (ended_at IS NULL OR ended_at >= started_at)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_meeting_sessions_open ON meeting_sessions (room_id) WHERE ended_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_meeting_sessions_room ON meeting_sessions (room_id, started_at DESC);

CREATE TABLE IF NOT EXISTS meeting_participants (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id   UUID NOT NULL REFERENCES meeting_sessions (id) ON DELETE CASCADE,
    user_id      UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    guest_name   VARCHAR(80) NULL,
    role         TEXT NOT NULL CHECK (role IN ('host', 'cohost', 'member', 'guest')),
    joined_at    TIMESTAMPTZ NULL,
    left_at      TIMESTAMPTZ NULL,
    admitted_by  UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT meeting_participants_identity_check CHECK (user_id IS NOT NULL OR guest_name IS NOT NULL),
    CONSTRAINT meeting_participants_leave_check CHECK (left_at IS NULL OR joined_at IS NULL OR left_at >= joined_at)
);

CREATE INDEX IF NOT EXISTS idx_meeting_participants_session ON meeting_participants (session_id);
CREATE INDEX IF NOT EXISTS idx_meeting_participants_user ON meeting_participants (user_id) WHERE user_id IS NOT NULL;

-- Invitations: internal users are identified by user_id, external guests by email. Personal links carry only the
-- SHA-256 hash of their token. Lobby requests hold the one-time ticket hash of a waiting guest; a ticket is consumed
-- by the join that follows an admission.

CREATE TABLE IF NOT EXISTS meeting_invitations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id     UUID NOT NULL REFERENCES meeting_rooms (id) ON DELETE CASCADE,
    user_id     UUID NULL REFERENCES users (id) ON DELETE CASCADE,
    email       VARCHAR(255) NULL,
    role        TEXT NOT NULL DEFAULT 'member' CHECK (role IN ('host', 'cohost', 'member', 'guest')),
    rsvp        TEXT NOT NULL DEFAULT 'needs_action'
                    CHECK (rsvp IN ('needs_action', 'accepted', 'declined', 'tentative')),
    token_hash  TEXT NULL UNIQUE,
    sent_at     TIMESTAMPTZ NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT meeting_invitations_target_check CHECK (user_id IS NOT NULL OR email IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_meeting_invitations_room ON meeting_invitations (room_id);
CREATE UNIQUE INDEX IF NOT EXISTS uq_meeting_invitations_user ON meeting_invitations (room_id, user_id)
    WHERE user_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS meeting_lobby_requests (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    room_id       UUID NOT NULL REFERENCES meeting_rooms (id) ON DELETE CASCADE,
    user_id       UUID NULL REFERENCES users (id) ON DELETE CASCADE,
    guest_name    VARCHAR(80) NULL,
    ticket_hash   TEXT NOT NULL UNIQUE,
    status        TEXT NOT NULL DEFAULT 'pending'
                      CHECK (status IN ('pending', 'admitted', 'denied', 'expired', 'cancelled')),
    requested_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at    TIMESTAMPTZ NOT NULL,
    decided_at    TIMESTAMPTZ NULL,
    decided_by    UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    consumed_at   TIMESTAMPTZ NULL,
    CONSTRAINT meeting_lobby_identity_check CHECK (user_id IS NOT NULL OR guest_name IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_meeting_lobby_room_status ON meeting_lobby_requests (room_id, status);
