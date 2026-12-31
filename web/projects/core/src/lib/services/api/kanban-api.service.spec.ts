import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { API_URL } from '../../config/api.config';
import { KanbanApiService } from './kanban-api.service';

describe('KanbanApiService', () => {
  let api: KanbanApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_URL, useValue: '/api' },
      ],
    });
    api = TestBed.inject(KanbanApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('reads a board with its lists and cards', () => {
    let names: unknown;
    api.getBoard('b1', true).subscribe((board) => {
      names = [board.organizationId, board.lists[0].cards[0].listId, board.lists[1].cards];
    });
    http.expectOne('/api/kanban/boards/b1?include_archived=true').flush({
      data: {
        id: 'b1',
        organization_id: 'o1',
        lists: [
          { id: 'l1', cards: [{ id: 'c1', list_id: 'l1' }] },
          { id: 'l2', cards: null },
        ],
      },
    });
    expect(names).toEqual(['o1', 'l1', []]);
  });

  it('places a moved card after another one', () => {
    api.moveCard('c1', 'l2', null).subscribe();
    const request = http.expectOne('/api/kanban/cards/c1/move');
    expect(request.request.body).toEqual({ list_id: 'l2', after_id: null });
    request.flush({ data: {} });
  });

  it('maps the members and sends their role', () => {
    let first: unknown;
    api.listMembers('b1').subscribe((members) => (first = members[0]));
    http
      .expectOne('/api/kanban/boards/b1/members')
      .flush({ data: [{ user_id: 'u1', name: 'Ana', role: 'editor' }] });
    expect(first).toEqual({ userId: 'u1', name: 'Ana', role: 'editor' });

    api.setMember('b1', 'u1', 'viewer').subscribe();
    const request = http.expectOne('/api/kanban/boards/b1/members/u1');
    expect(request.request.body).toEqual({ role: 'viewer' });
    request.flush(null);
  });
});
