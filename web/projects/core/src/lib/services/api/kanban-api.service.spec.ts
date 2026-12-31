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

  it('maps the file count of a card and its attachments on the detail', () => {
    let summary: unknown;
    let attachments: unknown;
    api.getCard('c1').subscribe((card) => {
      summary = card.files;
      attachments = card.attachments[0];
    });
    http.expectOne('/api/kanban/cards/c1').flush({
      data: {
        id: 'c1',
        list_id: 'l1',
        files: 2,
        checklists: null,
        comments: null,
        attachments: [
          {
            id: 'a1',
            file_name: 'plan.pdf',
            content_type: 'application/pdf',
            size: 42,
            created_at: 'd1',
          },
        ],
      },
    });
    expect(summary).toBe(2);
    expect(attachments).toEqual({
      id: 'a1',
      fileName: 'plan.pdf',
      contentType: 'application/pdf',
      size: 42,
      createdAt: 'd1',
    });
  });

  it('defaults the file count to zero when the card has none', () => {
    let files: unknown;
    api.getCard('c1').subscribe((card) => (files = card.files));
    http
      .expectOne('/api/kanban/cards/c1')
      .flush({ data: { id: 'c1', list_id: 'l1', checklists: null, comments: null } });
    expect(files).toBe(0);
  });

  it('lists the templates as they are', () => {
    let keys: unknown;
    api.listTemplates().subscribe((templates) => (keys = templates.map((t) => t.key)));
    http.expectOne('/api/kanban/templates').flush({
      data: [{ key: 'scrum', name: 'Scrum', description: 'd', lists: ['To do', 'Done'] }],
    });
    expect(keys).toEqual(['scrum']);
  });

  it('creates a board from a template', () => {
    api
      .createBoard({
        name: 'Sprint',
        description: '',
        visibility: 'org',
        background: 'blue',
        template: 'scrum',
      })
      .subscribe();
    const request = http.expectOne('/api/kanban/boards');
    expect(request.request.body).toEqual({
      name: 'Sprint',
      description: '',
      visibility: 'org',
      background: 'blue',
      template: 'scrum',
    });
    request.flush({
      data: {
        id: 'b1',
        organization_id: 'o1',
        name: 'Sprint',
        description: '',
        visibility: 'org',
        background: 'blue',
        role: 'owner',
        archived: false,
        version: 1,
      },
    });
  });

  it('maps the activity of a board to camelCase', () => {
    let first: unknown;
    api.listActivity('b1').subscribe((entries) => (first = entries[0]));
    http.expectOne('/api/kanban/boards/b1/activity').flush({
      data: [
        {
          id: 'e1',
          card_id: null,
          actor_name: 'Ana',
          action: 'board.created',
          detail: '',
          created_at: 'd1',
        },
      ],
    });
    expect(first).toEqual({
      id: 'e1',
      cardId: null,
      actorName: 'Ana',
      action: 'board.created',
      detail: '',
      createdAt: 'd1',
    });
  });

  it('filters the activity by card when a card is given', () => {
    let count: unknown;
    api.listActivity('b1', 'c1').subscribe((entries) => (count = entries.length));
    http.expectOne('/api/kanban/boards/b1/activity?card_id=c1').flush({
      data: [
        {
          id: 'e1',
          card_id: 'c1',
          actor_name: '',
          action: 'card.created',
          detail: 'x',
          created_at: 'd1',
        },
      ],
    });
    expect(count).toBe(1);
  });

  it('exports the board as a JSON file named after the board', () => {
    const created: Blob[] = [];
    const revoked: string[] = [];
    const view = window;
    const originalCreate = view.URL.createObjectURL;
    const originalRevoke = view.URL.revokeObjectURL;
    view.URL.createObjectURL = (blob: Blob | MediaSource) => {
      if (blob instanceof Blob) {
        created.push(blob);
      }
      return 'blob:corelog-export';
    };
    view.URL.revokeObjectURL = (url: string) => revoked.push(url);
    const clicks: string[] = [];
    const originalClick = HTMLAnchorElement.prototype.click;
    HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
      clicks.push(this.download);
    };

    try {
      api.exportBoard('b1', 'Roadmap').subscribe();
      http.expectOne('/api/kanban/boards/b1/export').flush({
        data: { format: 'corelog.kanban.board', version: 1, name: 'Roadmap' },
      });

      expect(created.length).toBe(1);
      expect(created[0].type).toBe('application/json');
      expect(revoked).toEqual(['blob:corelog-export']);
      expect(clicks).toEqual(['Roadmap.json']);
    } finally {
      HTMLAnchorElement.prototype.click = originalClick;
      view.URL.createObjectURL = originalCreate;
      view.URL.revokeObjectURL = originalRevoke;
    }
  });

  it('uploads an attachment as multipart form data', () => {
    const file = new File(['abc'], 'plan.pdf', { type: 'application/pdf' });
    api.uploadAttachment('c1', file).subscribe();
    const request = http.expectOne('/api/kanban/cards/c1/attachments');
    expect(request.request.method).toBe('POST');
    expect(request.request.body).toBeInstanceOf(FormData);
    expect((request.request.body as FormData).get('file')).toBeInstanceOf(File);
    request.flush({ data: { id: 'a1' } });
  });

  it('downloads an attachment as a blob and releases the object URL', () => {
    const revoked: string[] = [];
    const clicks: string[] = [];
    const view = window;
    const originalCreate = view.URL.createObjectURL;
    const originalRevoke = view.URL.revokeObjectURL;
    view.URL.createObjectURL = () => 'blob:corelog-attachment';
    view.URL.revokeObjectURL = (url: string) => revoked.push(url);
    const originalClick = HTMLAnchorElement.prototype.click;
    HTMLAnchorElement.prototype.click = function (this: HTMLAnchorElement) {
      clicks.push(this.download);
    };

    try {
      api
        .downloadAttachment({
          id: 'a1',
          fileName: 'plan.pdf',
          contentType: 'application/pdf',
          size: 3,
          createdAt: 'd1',
        })
        .subscribe();
      const request = http.expectOne('/api/kanban/attachments/a1');
      expect(request.request.method).toBe('GET');
      expect(request.request.responseType).toBe('blob');
      request.flush(new Blob(['abc']));

      expect(revoked).toEqual(['blob:corelog-attachment']);
      expect(clicks).toEqual(['plan.pdf']);
    } finally {
      HTMLAnchorElement.prototype.click = originalClick;
      view.URL.createObjectURL = originalCreate;
      view.URL.revokeObjectURL = originalRevoke;
    }
  });

  it('deletes an attachment by its id', () => {
    api.deleteAttachment('a1').subscribe();
    const request = http.expectOne('/api/kanban/attachments/a1');
    expect(request.request.method).toBe('DELETE');
    request.flush(null, { status: 204, statusText: 'No Content' });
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

  it('maps the team grants of a board', () => {
    let first: unknown;
    api.listTeams('b1').subscribe((teams) => (first = teams[0]));
    http.expectOne('/api/kanban/boards/b1/teams').flush({
      data: [{ team_id: 't1', name: 'Ventas', role: 'commenter', member_count: 3 }],
    });
    expect(first).toEqual({ teamId: 't1', name: 'Ventas', role: 'commenter', memberCount: 3 });
  });

  it('sends the role of a team grant and removes it', () => {
    api.setTeam('b1', 't1', 'editor').subscribe();
    const put = http.expectOne('/api/kanban/boards/b1/teams/t1');
    expect(put.request.method).toBe('PUT');
    expect(put.request.body).toEqual({ role: 'editor' });
    put.flush(null, { status: 204, statusText: 'No Content' });

    api.removeTeam('b1', 't1').subscribe();
    const remove = http.expectOne('/api/kanban/boards/b1/teams/t1');
    expect(remove.request.method).toBe('DELETE');
    remove.flush(null, { status: 204, statusText: 'No Content' });
  });
});
