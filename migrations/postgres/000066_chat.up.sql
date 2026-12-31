-- Chat: conversations (direct, group and channel), their members, messages, mentions and reactions.
-- The chat module owns these tables. It reads users, organizations, organization_members, teams and projects of the
-- monolith schema and never writes them. Additive only: CREATE ... IF NOT EXISTS.

-- Conversations of an organization and their settings.
CREATE TABLE IF NOT EXISTS chat_conversations (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id  UUID NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    kind             TEXT NOT NULL CHECK (kind IN ('dm', 'group', 'channel')),
    name             TEXT NOT NULL DEFAULT '' CHECK (char_length(name) <= 120),
    topic            TEXT NOT NULL DEFAULT '' CHECK (char_length(topic) <= 500),
    visibility       TEXT NOT NULL DEFAULT 'private' CHECK (visibility IN ('public', 'private')),
    team_id          UUID NULL REFERENCES teams (id) ON DELETE SET NULL,
    project_id       UUID NULL REFERENCES projects (id) ON DELETE SET NULL,
    -- Sorted user ids of a direct conversation ("<low>:<high>"), unique per organization.
    dm_key           TEXT NULL,
    -- Highest seq assigned in this conversation. Advanced in the same transaction as each message insert.
    last_message_seq BIGINT NOT NULL DEFAULT 0 CHECK (last_message_seq >= 0),
    created_by       UUID NOT NULL REFERENCES users (id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    archived_at      TIMESTAMPTZ NULL,
    CONSTRAINT chat_conversations_dm_key_check CHECK ((kind = 'dm') = (dm_key IS NOT NULL)),
    CONSTRAINT chat_conversations_public_scope_check CHECK (kind = 'channel' OR visibility = 'private'),
    CONSTRAINT chat_conversations_source_check CHECK (kind = 'channel' OR (team_id IS NULL AND project_id IS NULL)),
    CONSTRAINT chat_conversations_one_source_check CHECK (team_id IS NULL OR project_id IS NULL),
    CONSTRAINT chat_conversations_channel_name_check CHECK (kind <> 'channel' OR char_length(name) BETWEEN 1 AND 120)
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_chat_conversations_dm
    ON chat_conversations (organization_id, dm_key) WHERE kind = 'dm';

-- Channel names are unique per organization among active channels.
CREATE UNIQUE INDEX IF NOT EXISTS uq_chat_conversations_channel_name
    ON chat_conversations (organization_id, lower(name)) WHERE kind = 'channel' AND archived_at IS NULL;

CREATE INDEX IF NOT EXISTS idx_chat_conversations_org_kind
    ON chat_conversations (organization_id, kind);

CREATE INDEX IF NOT EXISTS idx_chat_conversations_team_id
    ON chat_conversations (team_id) WHERE team_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_chat_conversations_project_id
    ON chat_conversations (project_id) WHERE project_id IS NOT NULL;

-- Memberships. A left membership stays in the table with left_at set.
CREATE TABLE IF NOT EXISTS chat_conversation_members (
    conversation_id UUID NOT NULL REFERENCES chat_conversations (id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role            TEXT NOT NULL CHECK (role IN ('owner', 'member')),
    -- manual: added by a member or admin. sync: follows the team or project membership.
    source          TEXT NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'sync')),
    notify_level    TEXT NOT NULL DEFAULT 'all' CHECK (notify_level IN ('all', 'mentions', 'none')),
    muted_until     TIMESTAMPTZ NULL,
    -- Read marker: the highest seq this member has read. Unread count = conversation seq - last_read_seq.
    last_read_seq   BIGINT NOT NULL DEFAULT 0 CHECK (last_read_seq >= 0),
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    left_at         TIMESTAMPTZ NULL,
    PRIMARY KEY (conversation_id, user_id)
);

-- Lists of a user's active conversations and membership checks of the active rows.
CREATE INDEX IF NOT EXISTS idx_chat_members_user_active
    ON chat_conversation_members (user_id) WHERE left_at IS NULL;

-- Messages. seq is the per-conversation order: the send transaction assigns it after locking the conversation row, so
-- it has no gaps and no duplicates among committed messages (a rolled-back send rolls its increment back too).
CREATE TABLE IF NOT EXISTS chat_messages (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id    UUID NOT NULL REFERENCES chat_conversations (id) ON DELETE CASCADE,
    seq                BIGINT NOT NULL CHECK (seq > 0),
    author_id          UUID NOT NULL REFERENCES users (id),
    kind               TEXT NOT NULL DEFAULT 'user' CHECK (kind IN ('user', 'system')),
    body               TEXT NOT NULL CHECK (char_length(body) BETWEEN 1 AND 4000),
    -- Thread root of a reply. The composite key keeps a reply in the conversation of its root.
    parent_id          UUID NULL,
    thread_reply_count INT NOT NULL DEFAULT 0 CHECK (thread_reply_count >= 0),
    -- Client supplied Idempotency-Key of the send. A retry with the same key returns the stored message.
    idempotency_key    TEXT NULL CHECK (idempotency_key IS NULL OR char_length(idempotency_key) BETWEEN 1 AND 64),
    -- Starts at 1 and grows on every edit or delete; events carry it so clients order them.
    version            INT NOT NULL DEFAULT 1 CHECK (version >= 1),
    edited_at          TIMESTAMPTZ NULL,
    -- Soft delete. The body stays in the row for retention; the API never returns it once deleted.
    deleted_at         TIMESTAMPTZ NULL,
    deleted_by         UUID NULL REFERENCES users (id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chat_messages_conversation_seq_key UNIQUE (conversation_id, seq),
    CONSTRAINT chat_messages_conversation_id_key UNIQUE (conversation_id, id),
    CONSTRAINT chat_messages_parent_fk FOREIGN KEY (conversation_id, parent_id)
        REFERENCES chat_messages (conversation_id, id) ON DELETE CASCADE,
    CONSTRAINT chat_messages_idempotency_key_key UNIQUE (conversation_id, author_id, idempotency_key)
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_thread
    ON chat_messages (conversation_id, parent_id, seq) WHERE parent_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_chat_messages_author_id
    ON chat_messages (author_id);

-- Mentions are denormalised on write for the mentions inbox and unread mention counts.
-- A mention targets one user or one special group (@channel, @here).
CREATE TABLE IF NOT EXISTS chat_message_mentions (
    message_id      UUID NOT NULL REFERENCES chat_messages (id) ON DELETE CASCADE,
    conversation_id UUID NOT NULL REFERENCES chat_conversations (id) ON DELETE CASCADE,
    seq             BIGINT NOT NULL CHECK (seq > 0),
    user_id         UUID NULL REFERENCES users (id) ON DELETE CASCADE,
    special         TEXT NULL CHECK (special IN ('channel', 'here')),
    CONSTRAINT chat_message_mentions_target_check CHECK ((user_id IS NULL) <> (special IS NULL))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_chat_message_mentions_user
    ON chat_message_mentions (message_id, user_id) WHERE user_id IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_chat_message_mentions_special
    ON chat_message_mentions (message_id, special) WHERE special IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_chat_message_mentions_user
    ON chat_message_mentions (user_id, conversation_id, seq) WHERE user_id IS NOT NULL;

-- Reactions: one row per user, message and emoji.
CREATE TABLE IF NOT EXISTS chat_message_reactions (
    message_id UUID NOT NULL REFERENCES chat_messages (id) ON DELETE CASCADE,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    emoji      TEXT NOT NULL CHECK (char_length(emoji) BETWEEN 1 AND 32),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (message_id, user_id, emoji)
);
