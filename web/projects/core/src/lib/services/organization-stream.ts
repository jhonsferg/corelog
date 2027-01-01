import { DestroyRef, Injectable, inject } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Observable, Subject, debounceTime, filter } from 'rxjs';

import { API_URL } from '../config/api.config';
import { resetOnLogout } from '../state/session-scoped';
import { SseParser, type SseEvent } from '../utils/sse-parser';
import { SessionService } from './session.service';
import {
  STREAM_FETCH,
  STREAM_MAX_RETRY_MS,
  STREAM_RANDOM,
  STREAM_RETRY_MS,
} from './notification-stream';
import { TOKEN_EXPIRED_CODE, TokenRefreshService, isRenewalRefused } from './token-refresh.service';

/** Wait between the last change and the reload it causes: a burst of changes reloads once. */
export const LIVE_RELOAD_DEBOUNCE_MS = 500;
/** How often a reload that waits for a drag, a save or a read checks again. */
export const LIVE_RELOAD_RECHECK_MS = 300;

/** One change of an organization, as the stream sends it: identifiers only, in camelCase. */
export interface OrgChange {
  readonly type: string;
  readonly projectId: string | null;
  readonly boardId: string | null;
  readonly entityType: string | null;
  readonly entityId: string | null;
}

/**
 * What a subscriber receives. `resync` follows a reconnection: changes may have been missed while the
 * channel was down (the stream keeps no replay), so the screen must read its data again.
 */
export type OrgStreamSignal =
  | { readonly kind: 'change'; readonly change: OrgChange }
  | { readonly kind: 'resync' };

/** `org` events after which the channel must never reconnect. */
const FINAL_ORG_EVENTS = new Set(['stream_replaced', 'access_revoked', 'session_revoked']);

type Outcome = 'retry' | 'final';

interface RawChange {
  readonly type?: unknown;
  readonly project_id?: unknown;
  readonly board_id?: unknown;
  readonly entity_type?: unknown;
  readonly entity_id?: unknown;
}

/** Maps the data of a `change` event. Malformed data gives null. */
export function parseOrgChange(data: string): OrgChange | null {
  let raw: RawChange | null;
  try {
    raw = JSON.parse(data) as RawChange | null;
  } catch {
    return null;
  }
  if (!raw || typeof raw.type !== 'string') return null;
  return {
    type: raw.type,
    projectId: idOf(raw.project_id),
    boardId: idOf(raw.board_id),
    entityType: typeof raw.entity_type === 'string' ? raw.entity_type : null,
    entityId: idOf(raw.entity_id),
  };
}

function idOf(value: unknown): string | null {
  return typeof value === 'string' && value !== '' ? value : null;
}

function orgEventType(data: string): string | null {
  try {
    const raw = JSON.parse(data) as { type?: unknown } | null;
    return typeof raw?.type === 'string' ? raw.type : null;
  } catch {
    return null;
  }
}

/** Whether a 401 says the access token expired (a renewal can fix it). */
async function isExpiredResponse(response: Response): Promise<boolean> {
  try {
    const body = (await response.json()) as { error?: { code?: string } } | null;
    return body?.error?.code === TOKEN_EXPIRED_CODE;
  } catch {
    return false;
  }
}

interface ChannelDeps {
  readonly baseUrl: string;
  readonly fetchFn: typeof fetch;
  readonly random: () => number;
  readonly token: () => string | null;
  readonly renewToken: () => Promise<unknown>;
}

/**
 * The connection of one organization: one long `fetch` to `/organizations/{id}/stream`, read as SSE, with
 * the same backoff as the notification stream. It runs while it has subscribers; `close` ends it for good.
 */
class OrganizationChannel {
  readonly signals = new Subject<OrgStreamSignal>();

  private subscribers = 0;
  private running = false;
  private closed = false;
  private abort: AbortController | null = null;
  private waitTimer: ReturnType<typeof setTimeout> | null = null;
  private wakeUp: (() => void) | null = null;
  private retryMs = STREAM_RETRY_MS;
  private failures = 0;
  private hasConnected = false;
  private connectedToken: string | null = null;
  private renewedWhileOpen = false;

  constructor(
    readonly organizationId: string,
    private readonly deps: ChannelDeps,
    private readonly onClosed: () => void,
  ) {}

  /** A subscriber joined. The first one starts the connection. */
  attach(): void {
    this.subscribers += 1;
    if (!this.running && !this.closed) {
      this.running = true;
      void this.loop();
    }
  }

  /** A subscriber left. The last one closes the connection. */
  detach(): void {
    this.subscribers -= 1;
    if (this.subscribers <= 0) this.close();
  }

  /** Ends the connection, completes the subscribers and forgets the channel. Safe to call twice. */
  close(): void {
    if (this.closed) return;
    this.closed = true;
    this.running = false;
    this.abort?.abort();
    this.abort = null;
    this.clearWait();
    this.onClosed();
    this.signals.complete();
  }

  /** A renewed token replaces the one the open connection uses: it is cut and opened again with the new one. */
  onTokenRenewed(): void {
    if (!this.running || this.connectedToken === this.deps.token()) return;
    this.renewedWhileOpen = true;
    this.abort?.abort();
  }

  private async loop(): Promise<void> {
    while (this.running) {
      let outcome: Outcome;
      try {
        outcome = await this.connectOnce();
      } catch {
        outcome = 'retry';
      }
      if (!this.running || outcome === 'final') {
        this.close();
        return;
      }
      if (this.renewedWhileOpen) {
        // The token changed under the connection: reconnect at once. This is not a failure.
        this.renewedWhileOpen = false;
        continue;
      }
      this.failures += 1;
      await this.wait(this.delay());
    }
  }

  /** Time to wait before the next attempt: the server pace, doubled per repeated failure, with jitter. */
  private delay(): number {
    const grown = Math.min(STREAM_MAX_RETRY_MS, this.retryMs * 2 ** Math.max(0, this.failures - 1));
    const jitter = this.failures > 1 ? this.deps.random() * 0.2 * grown : 0;
    return Math.min(STREAM_MAX_RETRY_MS, Math.round(grown + jitter));
  }

  private wait(ms: number): Promise<void> {
    return new Promise((resolve) => {
      this.wakeUp = resolve;
      this.waitTimer = setTimeout(() => this.clearWait(), ms);
    });
  }

  private clearWait(): void {
    if (this.waitTimer) {
      clearTimeout(this.waitTimer);
      this.waitTimer = null;
    }
    this.wakeUp?.();
    this.wakeUp = null;
  }

  private async connectOnce(): Promise<Outcome> {
    const token = this.deps.token();
    if (!token) return 'final';
    this.connectedToken = token;
    const abort = new AbortController();
    this.abort = abort;
    const response = await this.deps.fetchFn(
      `${this.deps.baseUrl}/organizations/${this.organizationId}/stream`,
      {
        headers: { Authorization: `Bearer ${token}`, Accept: 'text/event-stream' },
        cache: 'no-store',
        signal: abort.signal,
      },
    );
    if (response.status === 401) {
      if (await isExpiredResponse(response)) {
        try {
          await this.deps.renewToken();
          return 'retry';
        } catch (error) {
          if (!isRenewalRefused(error)) return 'retry';
        }
      }
      return 'final';
    }
    // 403: API token. 404: not a member, or no such organization. Neither is worth a retry.
    if (response.status === 403 || response.status === 404) return 'final';
    if (!response.ok || !response.body) return 'retry';

    if (this.hasConnected) this.signals.next({ kind: 'resync' });
    this.hasConnected = true;

    const parser = new SseParser((ms) => (this.retryMs = Math.max(ms, 0)));
    const decoder = new TextDecoder();
    const reader = response.body.getReader();
    let first = true;
    for (;;) {
      const { done, value } = await reader.read();
      if (done || !this.running) return 'retry';
      if (first) {
        first = false;
        this.failures = 0;
      }
      for (const event of parser.push(decoder.decode(value, { stream: true }))) {
        if (this.handle(event) === 'final') {
          abort.abort();
          return 'final';
        }
      }
    }
  }

  private handle(event: SseEvent): Outcome | void {
    if (event.event === 'change') {
      const change = parseOrgChange(event.data);
      if (change) this.signals.next({ kind: 'change', change });
      return;
    }
    if (event.event === 'org') {
      const type = orgEventType(event.data);
      if (type !== null && FINAL_ORG_EVENTS.has(type)) return 'final';
    }
  }
}

/**
 * The live changes of an organization (`/organizations/{id}/stream`, see docs/organization-stream.md). One
 * connection per organization is shared by all its subscribers: it opens with the first one and closes when
 * the last one leaves, when the organization changes, or on logout. A stream that was replaced, or a
 * revoked membership or session, ends for good and is not reconnected.
 */
@Injectable({ providedIn: 'root' })
export class OrganizationStream {
  private readonly session = inject(SessionService);
  private readonly baseUrl = inject(API_URL);
  private readonly fetchFn = inject(STREAM_FETCH);
  private readonly random = inject(STREAM_RANDOM);
  private readonly refresh = inject(TokenRefreshService);

  private channel: OrganizationChannel | null = null;

  constructor() {
    resetOnLogout(() => this.channel?.close());
    this.refresh.renewed.pipe(takeUntilDestroyed()).subscribe(() => this.channel?.onTokenRenewed());
  }

  /** Signals of one organization. Watching another organization closes the connection of the first. */
  watch(organizationId: string): Observable<OrgStreamSignal> {
    return new Observable<OrgStreamSignal>((subscriber) => {
      const channel = this.channelFor(organizationId);
      const subscription = channel.signals.subscribe(subscriber);
      channel.attach();
      return () => {
        subscription.unsubscribe();
        channel.detach();
      };
    });
  }

  private channelFor(organizationId: string): OrganizationChannel {
    if (this.channel?.organizationId !== organizationId) {
      this.channel?.close();
      const created: OrganizationChannel = new OrganizationChannel(
        organizationId,
        {
          baseUrl: this.baseUrl,
          fetchFn: this.fetchFn,
          random: this.random,
          token: () => this.session.token(),
          renewToken: () => this.refresh.refresh(),
        },
        () => {
          if (this.channel === created) this.channel = null;
        },
      );
      this.channel = created;
    }
    return this.channel;
  }
}

/** A screen to reload when its organization changes. See `connectLiveReload`. */
export interface LiveReloadOptions {
  readonly organizationId: string;
  /** Whether a change concerns the open screen. A resync always does. */
  readonly relevant: (change: OrgChange) => boolean;
  /** Reads the screen again without a spinner. It must not be called again while it still runs. */
  readonly reload: () => void;
  /** True while the user drags or a write or read is in flight: the reload waits until it is false. */
  readonly busy: () => boolean;
}

/**
 * Reloads a screen when the organization changes. Call it in an injection context (a constructor).
 * Relevant signals are debounced, so a burst reloads once; a reload waits while `busy` is true and is
 * checked again until it is not, so reads never overlap and a change is never dropped.
 */
export function connectLiveReload(options: LiveReloadOptions): void {
  const stream = inject(OrganizationStream);
  const destroyRef = inject(DestroyRef);
  let pending = false;
  let timer: ReturnType<typeof setTimeout> | null = null;

  const run = (): void => {
    timer = null;
    if (!pending) return;
    if (options.busy()) {
      timer = setTimeout(run, LIVE_RELOAD_RECHECK_MS);
      return;
    }
    pending = false;
    options.reload();
  };

  stream
    .watch(options.organizationId)
    .pipe(
      filter((signal) => signal.kind === 'resync' || options.relevant(signal.change)),
      debounceTime(LIVE_RELOAD_DEBOUNCE_MS),
      takeUntilDestroyed(destroyRef),
    )
    .subscribe(() => {
      pending = true;
      if (timer) clearTimeout(timer);
      run();
    });

  destroyRef.onDestroy(() => {
    if (timer) clearTimeout(timer);
  });
}
