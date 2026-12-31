import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';

import { API_URL } from '../../config/api.config';
import { ChatApiService } from './chat-api.service';

describe('ChatApiService', () => {
  let api: ChatApiService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_URL, useValue: '/api' },
      ],
    });
    api = TestBed.inject(ChatApiService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('lists the conversations of one organization with unread counts', () => {
    let summary: unknown;
    api.listConversations('o1', { limit: 100 }).subscribe((page) => {
      summary = {
        first: page.items[0],
        next: page.nextCursor,
        limit: page.limit,
      };
    });
    const request = http.expectOne(
      (req) => req.url === '/api/chat/conversations' && req.method === 'GET',
    );
    expect(request.request.params.get('organization_id')).toBe('o1');
    expect(request.request.params.get('limit')).toBe('100');
    request.flush({
      data: {
        items: [
          {
            id: 'c1',
            organization_id: 'o1',
            kind: 'group',
            name: 'Equipo',
            topic: '',
            visibility: 'private',
            team_id: null,
            project_id: null,
            last_seq: 7,
            unread_count: 3,
            archived_at: null,
            created_at: 'd1',
            updated_at: 'd2',
            mention_count: 1,
            membership: {
              role: 'owner',
              notify_level: 'all',
              muted_until: null,
              last_read_seq: 4,
              joined_at: 'd0',
            },
          },
        ],
        meta: { next_cursor: 'c1', limit: 100 },
      },
    });
    expect(summary).toEqual({
      first: expect.objectContaining({
        id: 'c1',
        organizationId: 'o1',
        unreadCount: 3,
        mentionCount: 1,
        lastSeq: 7,
        teamId: null,
        membership: expect.objectContaining({
          role: 'owner',
          notifyLevel: 'all',
          lastReadSeq: 4,
        }),
      }),
      next: 'c1',
      limit: 100,
    });
  });

  it('omits the search parameter of public channels when there is none', () => {
    api.listPublicChannels('o1').subscribe();
    const request = http.expectOne((req) => req.url === '/api/chat/conversations/public');
    expect(request.request.params.has('q')).toBe(false);
    expect(request.request.params.get('organization_id')).toBe('o1');
    request.flush({ data: { items: null, meta: { next_cursor: null, limit: 50 } } });
  });

  it('pages messages backwards with before_seq', () => {
    let seqs: unknown;
    api.listMessages('c1', { beforeSeq: 20, limit: 50 }).subscribe((page) => {
      seqs = page.items.map((message) => message.seq);
    });
    const request = http.expectOne((req) => req.url === '/api/chat/conversations/c1/messages');
    expect(request.request.params.get('before_seq')).toBe('20');
    expect(request.request.params.has('after_seq')).toBe(false);
    request.flush({
      data: {
        items: [
          { id: 'm1', seq: 18, author: { id: 'u1', name: 'Ana' }, body: 'hola' },
          { id: 'm2', seq: 19, author: { id: 'u2', name: 'Luis' }, body: null, deleted: true },
        ],
        meta: { next_cursor: null, limit: 50 },
      },
    });
    expect(seqs).toEqual([18, 19]);
  });

  it('maps a message with its mentions and reactions', () => {
    let message: unknown;
    api.editMessage('c1', 'm1', 'nuevo').subscribe((m) => (message = m));
    const request = http.expectOne('/api/chat/conversations/c1/messages/m1');
    expect(request.request.method).toBe('PATCH');
    expect(request.request.body).toEqual({ body: 'nuevo' });
    request.flush({
      data: {
        id: 'm1',
        conversation_id: 'c1',
        seq: 4,
        author: { id: 'u1', name: 'Ana' },
        kind: 'user',
        body: 'nuevo',
        deleted: false,
        parent_id: null,
        thread_reply_count: 0,
        version: 2,
        edited_at: 'd3',
        created_at: 'd2',
        mentions: [
          { user_id: 'u2', special: null },
          { user_id: null, special: 'here' },
        ],
        reactions: [{ emoji: '👍', count: 2, me: true }],
      },
    });
    expect(message).toEqual(
      expect.objectContaining({
        id: 'm1',
        conversationId: 'c1',
        author: { id: 'u1', name: 'Ana' },
        body: 'nuevo',
        version: 2,
        editedAt: 'd3',
        mentions: [
          { userId: 'u2', special: null },
          { userId: null, special: 'here' },
        ],
        reactions: [{ emoji: '👍', count: 2, me: true }],
      }),
    );
  });

  it('sends a message with its idempotency key', () => {
    api.sendMessage('c1', { body: 'hola' }, 'key-1').subscribe();
    const request = http.expectOne('/api/chat/conversations/c1/messages');
    expect(request.request.method).toBe('POST');
    expect(request.request.headers.get('Idempotency-Key')).toBe('key-1');
    expect(request.request.body).toEqual({ body: 'hola' });
    request.flush({
      data: {
        id: 'm1',
        conversation_id: 'c1',
        seq: 1,
        author: { id: 'u1', name: 'Ana' },
        kind: 'user',
        body: 'hola',
        deleted: false,
        thread_reply_count: 0,
        version: 1,
        created_at: 'd1',
      },
    });
  });

  it('creates a group with its members', () => {
    api.createGroup({ organizationId: 'o1', name: 'Obra', memberIds: ['u2', 'u3'] }).subscribe();
    const request = http.expectOne('/api/chat/conversations/groups');
    expect(request.request.body).toEqual({
      organization_id: 'o1',
      name: 'Obra',
      member_ids: ['u2', 'u3'],
    });
    request.flush({ data: { membership: {} } });
  });

  it('moves the read marker of a conversation', () => {
    api.markRead('c1', 9).subscribe();
    const request = http.expectOne('/api/chat/conversations/c1/read');
    expect(request.request.method).toBe('PUT');
    expect(request.request.body).toEqual({ seq: 9 });
    request.flush(null, { status: 204, statusText: 'No Content' });
  });

  it('deletes an own message', () => {
    api.deleteMessage('c1', 'm1').subscribe();
    const request = http.expectOne('/api/chat/conversations/c1/messages/m1');
    expect(request.request.method).toBe('DELETE');
    request.flush(null, { status: 204, statusText: 'No Content' });
  });
});
