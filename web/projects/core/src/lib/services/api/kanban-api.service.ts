import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import {
  KanbanBoard,
  KanbanBoardContent,
  KanbanBoardInput,
  KanbanCard,
  KanbanCardDetail,
  KanbanChecklist,
  KanbanComment,
  KanbanLabel,
  KanbanList,
  KanbanMember,
  KanbanRole,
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
}

interface CommentDto {
  id: string;
  author_id: string | null;
  author_name: string;
  body: string;
  created_at: string;
}

interface CardDetailDto extends CardDto {
  checklists: KanbanChecklist[] | null;
  comments: CommentDto[] | null;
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

function toList(dto: ListDto): KanbanList {
  return { ...dto, cards: (dto.cards ?? []).map(toCard) };
}

/** Kanban boards of the active organization (see docs/kanban.md). */
@Injectable({ providedIn: 'root' })
export class KanbanApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = `${inject(API_URL)}/kanban`;

  listBoards(archived = false): Observable<KanbanBoard[]> {
    return this.http
      .get<{ data: BoardDto[] }>(`${this.baseUrl}/boards${archived ? '?archived=true' : ''}`)
      .pipe(map((response) => response.data.map(toBoard)));
  }

  createBoard(input: KanbanBoardInput): Observable<KanbanBoard> {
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
      })),
    );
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
}
