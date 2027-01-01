import { provideHttpClient } from '@angular/common/http';
import { provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { Subscription } from 'rxjs';
import { vi } from 'vitest';

import { provideCorelogTesting } from '../../testing';
import { STREAM_FETCH, STREAM_RANDOM } from './notification-stream';
import { SessionService } from './session.service';
import {
  LIVE_RELOAD_DEBOUNCE_MS,
  LIVE_RELOAD_RECHECK_MS,
  type OrgStreamSignal,
  OrganizationStream,
  connectLiveReload,
  parseOrgChange,
} from './organization-stream';

const OWN_SESSION = 'own-session';
const ORG = 'org-1';

function jwt(jti: string): string {
  return `h.${btoa(JSON.stringify({ jti }))}.s`;
}

/** A controllable response body: `push` delivers a chunk, `end` closes it. */
class FakeStream {
  private controller!: ReadableStreamDefaultController<Uint8Array>;
  readonly body = new ReadableStream<Uint8Array>({
    start: (controller) => (this.controller = controller),
  });
  push(text: string): void {
    this.controller.enqueue(new TextEncoder().encode(text));
  }
  end(): void {
    this.controller.close();
  }
}

interface Call {
  readonly headers: Record<string, string>;
  readonly signal: AbortSignal;
  readonly stream: FakeStream;
}

function changeFrame(data: Record<string, unknown>): string {
  return `event: change\ndata: ${JSON.stringify(data)}\n\n`;
}

function orgFrame(type: string): string {
  return `event: org\ndata: ${JSON.stringify({ type })}\n\n`;
}

function setup(responses: (Response | Error)[] = []) {
  const calls: Call[] = [];
  const fetchFn = vi.fn((_url: unknown, init?: RequestInit) => {
    const stream = new FakeStream();
    calls.push({
      headers: init?.headers as Record<string, string>,
      signal: init?.signal as AbortSignal,
      stream,
    });
    const next = responses.shift();
    if (next instanceof Error) return Promise.reject(next);
    return Promise.resolve(
      next ??
        new Response(stream.body, {
          status: 200,
          headers: { 'Content-Type': 'text/event-stream' },
        }),
    );
  });
  TestBed.configureTestingModule({
    providers: [
      provideCorelogTesting(),
      provideHttpClient(),
      provideHttpClientTesting(),
      { provide: STREAM_FETCH, useValue: fetchFn },
      { provide: STREAM_RANDOM, useValue: () => 0.5 },
    ],
  });
  TestBed.inject(SessionService).startSession(jwt(OWN_SESSION));
  return { stream: TestBed.inject(OrganizationStream), calls, fetchFn };
}

/** Subscriptions opened by a test; closed after it so no connection outlives it. */
const open: Subscription[] = [];

function watch(
  stream: OrganizationStream,
  seen: OrgStreamSignal[] = [],
  complete?: () => void,
): Subscription {
  const subscription = stream.watch(ORG).subscribe({
    next: (signal) => seen.push(signal),
    complete,
  });
  open.push(subscription);
  return subscription;
}

const flush = () => vi.advanceTimersByTimeAsync(0);

describe('parseOrgChange', () => {
  it('maps the identifiers to camelCase and drops malformed data', () => {
    expect(
      parseOrgChange(
        JSON.stringify({
          type: 'kanban.board_changed',
          board_id: 'b1',
          project_id: null,
          entity_type: 'board',
          entity_id: 'b1',
          actor_id: 'u1',
          at: '2027-01-01T00:00:00Z',
        }),
      ),
    ).toEqual({
      type: 'kanban.board_changed',
      projectId: null,
      boardId: 'b1',
      entityType: 'board',
      entityId: 'b1',
    });
    expect(parseOrgChange('not json')).toBeNull();
    expect(parseOrgChange('null')).toBeNull();
    expect(parseOrgChange('{"project_id":"p1"}')).toBeNull();
  });
});

describe('OrganizationStream', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.useFakeTimers();
  });

  afterEach(() => {
    open.splice(0).forEach((subscription) => subscription.unsubscribe());
    TestBed.resetTestingModule();
    vi.useRealTimers();
  });

  it('shares one authenticated connection and closes it with the last subscriber', async () => {
    const { stream, calls, fetchFn } = setup();
    const first = watch(stream);
    const second = watch(stream);
    await flush();
    expect(fetchFn).toHaveBeenCalledTimes(1);
    expect(fetchFn.mock.calls[0][0]).toBe('/api/v1/organizations/org-1/stream');
    expect(calls[0].headers['Authorization']).toBe(`Bearer ${jwt(OWN_SESSION)}`);

    first.unsubscribe();
    expect(calls[0].signal.aborted).toBe(false);
    second.unsubscribe();
    expect(calls[0].signal.aborted).toBe(true);
  });

  it('forwards the changes it receives and ignores malformed ones', async () => {
    const { stream, calls } = setup();
    const seen: OrgStreamSignal[] = [];
    watch(stream, seen);
    await flush();
    calls[0].stream.push(
      changeFrame({
        type: 'issue.updated',
        project_id: 'p1',
        entity_type: 'issue',
        entity_id: 'i1',
        at: '2027-01-01T00:00:00Z',
      }) + 'event: change\ndata: not json\n\n',
    );
    await flush();
    expect(seen).toEqual([
      {
        kind: 'change',
        change: {
          type: 'issue.updated',
          projectId: 'p1',
          boardId: null,
          entityType: 'issue',
          entityId: 'i1',
        },
      },
    ]);
  });

  it.each(['access_revoked', 'session_revoked', 'stream_replaced'])(
    'ends for good after %s and does not reconnect',
    async (type) => {
      const { stream, calls, fetchFn } = setup();
      const complete = vi.fn();
      watch(stream, [], complete);
      await flush();
      calls[0].stream.push(orgFrame(type));
      await flush();
      expect(complete).toHaveBeenCalledTimes(1);
      await vi.advanceTimersByTimeAsync(60_000);
      expect(fetchFn).toHaveBeenCalledTimes(1);
    },
  );

  it('reconnects after a drop and announces a resync', async () => {
    const { stream, calls, fetchFn } = setup();
    const seen: OrgStreamSignal[] = [];
    watch(stream, seen);
    await flush();
    calls[0].stream.end();
    await flush();
    expect(fetchFn).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(3000);
    await flush();
    expect(fetchFn).toHaveBeenCalledTimes(2);
    expect(seen).toEqual([{ kind: 'resync' }]);
  });

  it.each([403, 404])('does not retry after %i', async (status) => {
    const { stream, fetchFn } = setup([new Response('no', { status })]);
    const complete = vi.fn();
    watch(stream, [], complete);
    await flush();
    await vi.advanceTimersByTimeAsync(60_000);
    expect(fetchFn).toHaveBeenCalledTimes(1);
    expect(complete).toHaveBeenCalledTimes(1);
  });

  it('closes the connection of the previous organization when another one is watched', async () => {
    const { stream, calls } = setup();
    const complete = vi.fn();
    watch(stream, [], complete);
    await flush();
    open.push(stream.watch('org-2').subscribe());
    await flush();
    expect(calls[0].signal.aborted).toBe(true);
    expect(complete).toHaveBeenCalledTimes(1);
  });
});

describe('connectLiveReload', () => {
  beforeEach(() => {
    localStorage.clear();
    vi.useFakeTimers();
  });

  afterEach(() => {
    open.splice(0).forEach((subscription) => subscription.unsubscribe());
    TestBed.resetTestingModule();
    vi.useRealTimers();
  });

  it('reloads once for a burst of relevant changes', async () => {
    const { calls } = setup();
    const reload = vi.fn();
    TestBed.runInInjectionContext(() =>
      connectLiveReload({
        organizationId: ORG,
        relevant: (change) => change.projectId === 'p1',
        reload,
        busy: () => false,
      }),
    );
    await flush();
    calls[0].stream.push(
      changeFrame({ type: 'issue.created', project_id: 'p1' }) +
        changeFrame({ type: 'issue.updated', project_id: 'p1' }) +
        changeFrame({ type: 'issue.updated', project_id: 'p2' }),
    );
    await flush();
    await vi.advanceTimersByTimeAsync(LIVE_RELOAD_DEBOUNCE_MS - 1);
    expect(reload).not.toHaveBeenCalled();
    await vi.advanceTimersByTimeAsync(1);
    expect(reload).toHaveBeenCalledTimes(1);
  });

  it('waits while the screen is busy and then reloads once', async () => {
    const { calls } = setup();
    const reload = vi.fn();
    let busy = true;
    TestBed.runInInjectionContext(() =>
      connectLiveReload({
        organizationId: ORG,
        relevant: () => true,
        reload,
        busy: () => busy,
      }),
    );
    await flush();
    calls[0].stream.push(changeFrame({ type: 'issue.transitioned', project_id: 'p1' }));
    await vi.advanceTimersByTimeAsync(LIVE_RELOAD_DEBOUNCE_MS + 1000);
    expect(reload).not.toHaveBeenCalled();

    busy = false;
    await vi.advanceTimersByTimeAsync(LIVE_RELOAD_RECHECK_MS);
    expect(reload).toHaveBeenCalledTimes(1);
    await vi.advanceTimersByTimeAsync(LIVE_RELOAD_DEBOUNCE_MS * 2);
    expect(reload).toHaveBeenCalledTimes(1);
  });
});
