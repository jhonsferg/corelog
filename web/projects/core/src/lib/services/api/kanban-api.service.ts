import { HttpClient } from '@angular/common/http';
import { DOCUMENT, Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import {
  KanbanActivity,
  KanbanAttachment,
  KanbanBoard,
  KanbanBoardContent,
  KanbanBoardCreateInput,
  KanbanBoardInput,
  KanbanCard,
  KanbanCardDetail,
  KanbanChecklist,
  KanbanComment,
  KanbanLabel,
  KanbanList,
  KanbanMember,
  KanbanRole,
  KanbanTeam,
  KanbanTeamRole,
  KanbanTemplate,
} from '../../models';

interface BoardDto extends Omit<KanbanBoard, 'organizationId'> {
  organization_id: string;
}

interface CardDto {
  id: string;
  list_id: string;
  title: string;
  description: string;
  archived: boolean;
  version: number;
  due_date?: string | null;
  done?: boolean;
  label_ids?: string[];
  assignee_ids?: string[];
  tasks?: number;
  tasks_done?: number;
  comment_count?: number;
  files?: number;
}

interface CommentDto {
  id: string;
  author_id: string | null;
  author_name: string;
  body: string;
  created_at: string;
}

interface AttachmentDto {
  id: string;
  file_name: string;
  content_type: string;
  size: number;
  created_at: string;
}

interface ActivityDto {
  id: string;
  card_id: string | null;
  actor_name: string;
  action: string;
  detail: string;
  created_at: string;
}

interface CardDetailDto extends CardDto {
  checklists: KanbanChecklist[] | null;
  comments: CommentDto[] | null;
  attachments: AttachmentDto[] | null;
}

interface ListDto extends Omit<KanbanList, 'cards'> {
  cards: CardDto[] | null;
}

interface ContentDto extends BoardDto {
  lists: ListDto[] | null;
  labels?: KanbanLabel[] | null;
}

interface MemberDto {
  user_id: string;
  name: string;
  role: KanbanRole;
}

interface TeamDto {
  team_id: string;
  name: string;
  role: KanbanTeamRole;
  member_count: number;
}

function toTeam(dto: TeamDto): KanbanTeam {
  return { teamId: dto.team_id, name: dto.name, role: dto.role, memberCount: dto.member_count };
}

function toBoard({ organization_id, ...dto }: BoardDto): KanbanBoard {
  return { ...dto, organizationId: organization_id };
}

function toCard(dto: CardDto): KanbanCard {
  return {
    id: dto.id,
    listId: dto.list_id,
    title: dto.title,
    description: dto.description,
    archived: dto.archived,
    version: dto.version,
    dueDate: dto.due_date ?? null,
    done: dto.done ?? false,
    labelIds: dto.label_ids ?? [],
    assigneeIds: dto.assignee_ids ?? [],
    tasks: dto.tasks ?? 0,
    tasksDone: dto.tasks_done ?? 0,
    commentCount: dto.comment_count ?? 0,
    files: dto.files ?? 0,
  };
}

function toComment(dto: CommentDto): KanbanComment {
  return {
    id: dto.id,
    authorId: dto.author_id,
    authorName: dto.author_name,
    body: dto.body,
    createdAt: dto.created_at,
  };
}

function toAttachment(dto: AttachmentDto): KanbanAttachment {
  return {
    id: dto.id,
    fileName: dto.file_name,
    contentType: dto.content_type,
    size: dto.size,
    createdAt: dto.created_at,
  };
}

function toActivity(dto: ActivityDto): KanbanActivity {
  return {
    id: dto.id,
    cardId: dto.card_id,
    actorName: dto.actor_name,
    action: dto.action,
    detail: dto.detail,
    createdAt: dto.created_at,
  };
}

function toList(dto: ListDto): KanbanList {
  return { ...dto, cards: (dto.cards ?? []).map(toCard) };
}

/** Kanban boards of the active organization (see docs/kanban.md). */
@Injectable({ providedIn: 'root' })
export class KanbanApiService {
  private readonly http = inject(HttpClient);
  private readonly document = inject(DOCUMENT);
  private readonly baseUrl = `${inject(API_URL)}/kanban`;

  listBoards(archived = false): Observable<KanbanBoard[]> {
    return this.http
      .get<{ data: BoardDto[] }>(`${this.baseUrl}/boards${archived ? '?archived=true' : ''}`)
      .pipe(map((response) => response.data.map(toBoard)));
  }

  /** Built-in board layouts that createBoard accepts as `template`. */
  listTemplates(): Observable<KanbanTemplate[]> {
    return this.http
      .get<{ data: KanbanTemplate[] }>(`${this.baseUrl}/templates`)
      .pipe(map((response) => response.data));
  }

  /** Board activity, or only the entries of one card when cardId is given. */
  listActivity(boardId: string, cardId?: string): Observable<KanbanActivity[]> {
    const query = cardId ? `?card_id=${encodeURIComponent(cardId)}` : '';
    return this.http
      .get<{ data: ActivityDto[] }>(`${this.board(boardId)}/activity${query}`)
      .pipe(map((response) => response.data.map(toActivity)));
  }

  /** Saves the board as a JSON file named after the board. */
  exportBoard(boardId: string, boardName: string): Observable<void> {
    return this.http
      .get<{ data: unknown }>(`${this.board(boardId)}/export`)
      .pipe(
        map(({ data }) =>
          this.saveBlob(
            new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }),
            `${boardName}.json`,
          ),
        ),
      );
  }

  createBoard(input: KanbanBoardCreateInput): Observable<KanbanBoard> {
    return this.http
      .post<{ data: BoardDto }>(`${this.baseUrl}/boards`, input)
      .pipe(map((response) => toBoard(response.data)));
  }

  getBoard(id: string, includeArchived = false): Observable<KanbanBoardContent> {
    const query = includeArchived ? '?include_archived=true' : '';
    return this.http.get<{ data: ContentDto }>(`${this.board(id)}${query}`).pipe(
      map(({ data: { lists, labels, ...board } }) => ({
        ...toBoard(board),
        lists: (lists ?? []).map(toList),
        labels: labels ?? [],
      })),
    );
  }

  updateBoard(
    id: string,
    patch: Partial<KanbanBoardInput> & { readonly archived?: boolean; readonly version: number },
  ): Observable<KanbanBoard> {
    return this.http
      .patch<{ data: BoardDto }>(this.board(id), patch)
      .pipe(map((response) => toBoard(response.data)));
  }

  deleteBoard(id: string): Observable<void> {
    return this.http.delete<void>(this.board(id));
  }

  listMembers(boardId: string): Observable<KanbanMember[]> {
    return this.http
      .get<{ data: MemberDto[] }>(`${this.board(boardId)}/members`)
      .pipe(
        map((response) =>
          response.data.map((dto) => ({ userId: dto.user_id, name: dto.name, role: dto.role })),
        ),
      );
  }

  setMember(boardId: string, userId: string, role: KanbanRole): Observable<void> {
    return this.http.put<void>(this.member(boardId, userId), { role });
  }

  removeMember(boardId: string, userId: string): Observable<void> {
    return this.http.delete<void>(this.member(boardId, userId));
  }

  /** Teams with a role on the board. */
  listTeams(boardId: string): Observable<KanbanTeam[]> {
    return this.http
      .get<{ data: TeamDto[] }>(`${this.board(boardId)}/teams`)
      .pipe(map((response) => response.data.map(toTeam)));
  }

  /** Gives every member of a team a role on the board (owners only). A team is never an owner. */
  setTeam(boardId: string, teamId: string, role: KanbanTeamRole): Observable<void> {
    return this.http.put<void>(this.team(boardId, teamId), { role });
  }

  removeTeam(boardId: string, teamId: string): Observable<void> {
    return this.http.delete<void>(this.team(boardId, teamId));
  }

  createList(boardId: string, name: string): Observable<unknown> {
    return this.http.post(`${this.board(boardId)}/lists`, { name });
  }

  updateList(
    id: string,
    patch: { readonly name?: string; readonly archived?: boolean },
  ): Observable<unknown> {
    return this.http.patch(this.list(id), patch);
  }

  moveList(id: string, afterId: string | null): Observable<unknown> {
    return this.http.post(`${this.list(id)}/move`, { after_id: afterId });
  }

  createCard(listId: string, title: string): Observable<unknown> {
    return this.http.post(`${this.list(listId)}/cards`, { title });
  }

  updateCard(
    id: string,
    patch: {
      readonly title?: string;
      readonly description?: string;
      readonly archived?: boolean;
      readonly version: number;
    },
  ): Observable<KanbanCard> {
    return this.http
      .patch<{ data: CardDto }>(this.card(id), patch)
      .pipe(map((response) => toCard(response.data)));
  }

  moveCard(id: string, listId: string, afterId: string | null): Observable<unknown> {
    return this.http.post(`${this.card(id)}/move`, { list_id: listId, after_id: afterId });
  }

  deleteCard(id: string): Observable<void> {
    return this.http.delete<void>(this.card(id));
  }

  getCard(id: string): Observable<KanbanCardDetail> {
    return this.http.get<{ data: CardDetailDto }>(this.card(id)).pipe(
      map(({ data }) => ({
        ...toCard(data),
        checklists: data.checklists ?? [],
        comments: (data.comments ?? []).map(toComment),
        attachments: (data.attachments ?? []).map(toAttachment),
      })),
    );
  }

  /** Attaches one file (multipart field "file"). The browser sets the multipart boundary. */
  uploadAttachment(cardId: string, file: File): Observable<unknown> {
    const body = new FormData();
    body.append('file', file);
    return this.http.post(`${this.card(cardId)}/attachments`, body);
  }

  /** Fetches the file and saves it under its original name. */
  downloadAttachment(attachment: KanbanAttachment): Observable<void> {
    return this.http
      .get(this.item('attachments', attachment.id), { responseType: 'blob' })
      .pipe(map((blob) => this.saveBlob(blob, attachment.fileName)));
  }

  deleteAttachment(id: string): Observable<unknown> {
    return this.http.delete(this.item('attachments', id));
  }

  createLabel(boardId: string, name: string, color: string): Observable<unknown> {
    return this.http.post(`${this.board(boardId)}/labels`, { name, color });
  }

  deleteLabel(id: string): Observable<unknown> {
    return this.http.delete(this.item('labels', id));
  }

  setCardLabels(cardId: string, labelIds: readonly string[]): Observable<unknown> {
    return this.http.put(`${this.card(cardId)}/labels`, { label_ids: labelIds });
  }

  setCardAssignees(cardId: string, userIds: readonly string[]): Observable<unknown> {
    return this.http.put(`${this.card(cardId)}/assignees`, { user_ids: userIds });
  }

  setCardDue(cardId: string, dueDate: string | null, done: boolean): Observable<unknown> {
    return this.http.put(`${this.card(cardId)}/due`, { due_date: dueDate, done });
  }

  createChecklist(cardId: string, title: string): Observable<unknown> {
    return this.http.post(`${this.card(cardId)}/checklists`, { title });
  }

  deleteChecklist(id: string): Observable<unknown> {
    return this.http.delete(this.item('checklists', id));
  }

  createChecklistItem(checklistId: string, text: string): Observable<unknown> {
    return this.http.post(`${this.item('checklists', checklistId)}/items`, { text });
  }

  updateChecklistItem(
    id: string,
    patch: { readonly text?: string; readonly done?: boolean },
  ): Observable<unknown> {
    return this.http.patch(this.item('checklist-items', id), patch);
  }

  deleteChecklistItem(id: string): Observable<unknown> {
    return this.http.delete(this.item('checklist-items', id));
  }

  createComment(cardId: string, body: string): Observable<unknown> {
    return this.http.post(`${this.card(cardId)}/comments`, { body });
  }

  updateComment(id: string, body: string): Observable<unknown> {
    return this.http.patch(this.item('comments', id), { body });
  }

  deleteComment(id: string): Observable<unknown> {
    return this.http.delete(this.item('comments', id));
  }

  /** Saves a blob through a temporary object URL, as a browser download. */
  private saveBlob(blob: Blob, fileName: string): void {
    const view = this.document.defaultView;
    if (!view) {
      return;
    }
    const url = view.URL.createObjectURL(blob);
    const link = this.document.createElement('a');
    link.href = url;
    link.download = fileName;
    link.click();
    view.URL.revokeObjectURL(url);
  }

  private item(collection: string, id: string): string {
    return `${this.baseUrl}/${collection}/${encodeURIComponent(id)}`;
  }

  private board(id: string): string {
    return `${this.baseUrl}/boards/${encodeURIComponent(id)}`;
  }

  private list(id: string): string {
    return `${this.baseUrl}/lists/${encodeURIComponent(id)}`;
  }

  private card(id: string): string {
    return `${this.baseUrl}/cards/${encodeURIComponent(id)}`;
  }

  private member(boardId: string, userId: string): string {
    return `${this.board(boardId)}/members/${encodeURIComponent(userId)}`;
  }

  private team(boardId: string, teamId: string): string {
    return `${this.board(boardId)}/teams/${encodeURIComponent(teamId)}`;
  }
}
