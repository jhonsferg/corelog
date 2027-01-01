/** Repository host that a git connection receives events from. */
export type GitProvider = 'github' | 'gitlab';

/** Connection between a project and a GitHub or GitLab repository, as listed. Never carries the secret. */
export interface GitConnection {
  readonly id: string;
  readonly projectId: string;
  readonly provider: GitProvider;
  readonly name: string;
  readonly createdBy: string | null;
  readonly createdAt: string;
}

/** Connection returned by its creation, with the webhook URL and the signing secret (shown once). */
export interface CreatedGitConnection {
  readonly connection: GitConnection;
  readonly webhookUrl: string;
  readonly secret: string;
}

export interface GitConnectionDraft {
  readonly provider: GitProvider;
  readonly name: string;
}
