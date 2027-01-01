import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import type {
  CreatedGitConnection,
  GitConnection,
  GitConnectionDraft,
  GitProvider,
} from '../../models';
import { silentRequest } from '../../utils/silent-request';

interface GitConnectionDto {
  readonly id: string;
  readonly project_id: string;
  readonly provider: GitProvider;
  readonly name: string;
  readonly created_by?: string | null;
  readonly created_at: string;
}

interface GitConnectionCreatedDto extends GitConnectionDto {
  readonly webhook_url: string;
  readonly secret: string;
}

export function toGitConnection(dto: GitConnectionDto): GitConnection {
  return {
    id: dto.id,
    projectId: dto.project_id,
    provider: dto.provider,
    name: dto.name,
    createdBy: dto.created_by ?? null,
    createdAt: dto.created_at,
  };
}

/**
 * Git connections of a project: list, create and delete. Only project managers reach these routes. The signing
 * secret comes back from the creation only; the list never carries it.
 */
@Injectable({ providedIn: 'root' })
export class GitConnectionApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = inject(API_URL);

  private path(projectId: string, id?: string): string {
    const base = `${this.baseUrl}/projects/${encodeURIComponent(projectId)}/git/connections`;
    return id ? `${base}/${encodeURIComponent(id)}` : base;
  }

  list(projectId: string): Observable<readonly GitConnection[]> {
    return this.http
      .get<{ data: GitConnectionDto[] | null }>(this.path(projectId), { context: silentRequest() })
      .pipe(map((body) => (body.data ?? []).map(toGitConnection)));
  }

  create(projectId: string, draft: GitConnectionDraft): Observable<CreatedGitConnection> {
    return this.http
      .post<{ data: GitConnectionCreatedDto }>(
        this.path(projectId),
        { provider: draft.provider, name: draft.name },
        { context: silentRequest() },
      )
      .pipe(
        map(({ data }) => ({
          connection: toGitConnection(data),
          webhookUrl: data.webhook_url,
          secret: data.secret,
        })),
      );
  }

  remove(projectId: string, id: string): Observable<void> {
    return this.http.delete<void>(this.path(projectId, id), { context: silentRequest() });
  }
}
