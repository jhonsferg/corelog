import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';

import { API_URL } from '../../config/api.config';
import {
  KanbanBoard,
  KanbanBoardContent,
  KanbanBoardInput,
  KanbanCard,
  KanbanList,
  KanbanMember,
  KanbanRole,
} from '../../models';

interface BoardDto extends Omit<KanbanBoard, 'organizationId'> {
  organization_id: string;
}

interface CardDto extends Omit<KanbanCard, 'listId'> {
  list_id: string;
}

interface ListDto extends Omit<KanbanList, 'cards'> {
  cards: CardDto[] | null;
}

interface ContentDto extends BoardDto {
  lists: ListDto[] | null;
}

interface MemberDto {
  user_id: string;
  name: string;
  role: KanbanRole;
}

function toBoard({ organization_id, ...dto }: BoardDto): KanbanBoard {
  return { ...dto, organizationId: organization_id };
}

function toCard({ list_id, ...dto }: CardDto): KanbanCard {
  return { ...dto, listId: list_id };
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
      map(({ data: { lists, ...board } }) => ({
        ...toBoard(board),
        lists: (lists ?? []).map(toList),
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
