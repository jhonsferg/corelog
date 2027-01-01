-- Git integration. A connection belongs to a project and receives the webhooks of one repository host (GitHub or
-- GitLab). Its signing secret is stored encrypted (AES-GCM), like the secrets of the outgoing webhooks.
CREATE TABLE IF NOT EXISTS git_connections (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       UUID NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    provider         VARCHAR(10) NOT NULL CHECK (provider IN ('github', 'gitlab')),
    name             VARCHAR(120) NOT NULL,
    secret_encrypted BYTEA NOT NULL,
    created_by       UUID NULL REFERENCES users (id) ON DELETE SET NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_git_connections_project ON git_connections (project_id);

-- One row per accepted delivery. The primary key makes a redelivered event a no-op.
CREATE TABLE IF NOT EXISTS git_deliveries (
    connection_id UUID NOT NULL REFERENCES git_connections (id) ON DELETE CASCADE,
    delivery_id   VARCHAR(128) NOT NULL,
    received_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (connection_id, delivery_id)
);

-- Links between an issue and a commit, branch, pull request or merge request. Only the reference, a short title
-- and an http(s) URL are stored; commit messages and bodies are read for issue keys and then discarded.
CREATE TABLE IF NOT EXISTS git_issue_links (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    issue_id      UUID NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
    connection_id UUID NOT NULL REFERENCES git_connections (id) ON DELETE CASCADE,
    kind          VARCHAR(20) NOT NULL CHECK (kind IN ('commit', 'branch', 'pull_request', 'merge_request')),
    ref           VARCHAR(200) NOT NULL,
    title         VARCHAR(200) NOT NULL DEFAULT '',
    url           VARCHAR(2000) NOT NULL DEFAULT '' CHECK (url = '' OR url ~* '^https?://'),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_git_issue_links UNIQUE (issue_id, connection_id, kind, ref)
);

CREATE INDEX IF NOT EXISTS idx_git_issue_links_issue ON git_issue_links (issue_id, created_at);
CREATE INDEX IF NOT EXISTS idx_git_issue_links_connection ON git_issue_links (connection_id);
