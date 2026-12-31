import { Injectable, InjectionToken, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { Observable, Subject } from 'rxjs';

import { API_URL } from '../config/api.config';
import type { ChatEvent } from '../models/chat.model';
import { resetOnLogout } from '../state/session-scoped';
import { SseParser, type SseEvent } from '../utils/sse-parser';
import { SessionService } from './session.service';
import { TOKEN_EXPIRED_CODE, TokenRefreshService, isRenewalRefused } from './token-refresh.service';

/** The `fetch` used to open the stream. Replaced in tests. */
export const CHAT_STREAM_FETCH = new InjectionToken<typeof fetch>('CHAT_STREAM_FETCH', {
  providedIn: 'root',
  factory: () => (input, init) => fetch(input, init),
});

/** Wait before reconnecting when the server did not announce one. */
export const CHAT_STREAM_RETRY_MS = 3000;
/** The wait never grows beyond this, however many attempts failed. */
export const CHAT_STREAM_MAX_RETRY_MS = 30_000;

type Outcome = 'retry' | 'final';

function text(value: unknown): string | null {
  return typeof value === 'string' ? value : null;
}

/**
 * Live events of the chat (`GET /chat/stream`), read with `fetch` because EventSource cannot send
 * the bearer header. The stream carries no history and its events hold identifiers only: a
 * subscriber reloads what it shows. After a failure the stream reconnects with a growing wait.
 * Only the feature that shows chat calls start and stop.
 */
@Injectable({ providedIn: 'root' })
export class ChatStream {
  private readonly session = inject(SessionService);
  private readonly refresh = inject(TokenRefreshService);
  private readonly baseUrl = inject(API_URL);
  private readonly fetchFn = inject(CHAT_STREAM_FETCH);

  private readonly eventsSubject = new Subject<ChatEvent>();
  private readonly connectedState = signal(false);

  /** Every chat event the open stream delivers. */
  readonly events: Observable<ChatEvent> = this.eventsSubject.asObservable();
  /** True while the stream is open. */
  readonly connected = this.connectedState.asReadonly();

  private running = false;
  private abort: AbortController | null = null;
  private waitTimer: ReturnType<typeof setTimeout> | null = null;
  private wakeUp: (() => void) | null = null;
  private retryMs = CHAT_STREAM_RETRY_MS;
  private failures = 0;
  /** Set when a renewed token cut the open stream: the next attempt is immediate. */
  private renewedWhileOpen = false;

  constructor() {
    resetOnLogout(() => this.stop());
    this.refresh.renewed.pipe(takeUntilDestroyed()).subscribe(() => this.onTokenRenewed());
  }

  /** Opens the stream. Calling it again while it runs, or without a session, has no effect. */
  start(): void {
    if (this.running || !this.session.token()) {
      return;
    }
    this.running = true;
    this.failures = 0;
    this.retryMs = CHAT_STREAM_RETRY_MS;
    void this.loop();
  }

  /** Closes the stream. Called when the chat screen is left and on logout. */
  stop(): void {
    this.running = false;
    this.abort?.abort();
    this.abort = null;
    this.clearWait();
    this.renewedWhileOpen = false;
    this.connectedState.set(false);
  }

  private async loop(): Promise<void> {
    while (this.running) {
      let outcome: Outcome;
      try {
        outcome = await this.connectOnce();
      } catch {
        outcome = 'retry';
      }
      this.connectedState.set(false);
      if (!this.running || outcome === 'final') {
        return;
      }
      if (this.renewedWhileOpen) {
        // The token changed under the open stream: reconnect at once. This is not a failure.
        this.renewedWhileOpen = false;
        continue;
      }
      this.failures += 1;
      await this.wait(this.delay());
    }
  }

  /** Time to wait before the next attempt: the server pace, doubled per repeated failure. */
  private delay(): number {
    const grown = Math.min(
      CHAT_STREAM_MAX_RETRY_MS,
      this.retryMs * 2 ** Math.max(0, this.failures - 1),
    );
    return Math.round(grown);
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

  /** A renewed token replaces the one the open stream uses: cut it and reopen with the new one. */
  private onTokenRenewed(): void {
    if (!this.running) {
      return;
    }
    this.renewedWhileOpen = true;
    this.abort?.abort();
  }

  /** Whether a 401 says the access token expired (a renewal can fix it). */
  private async isExpiredResponse(response: Response): Promise<boolean> {
    try {
      const body = (await response.json()) as { error?: { code?: string } } | null;
      return body?.error?.code === TOKEN_EXPIRED_CODE;
    } catch {
      return false;
    }
  }

  private async connectOnce(): Promise<Outcome> {
    const token = this.session.token();
    if (!token) {
      this.stop();
      return 'final';
    }
    const abort = new AbortController();
    this.abort = abort;
    const response = await this.fetchFn(`${this.baseUrl}/chat/stream`, {
      headers: { Authorization: `Bearer ${token}`, Accept: 'text/event-stream' },
      cache: 'no-store',
      signal: abort.signal,
    });
    if (response.status === 401) {
      if (await this.isExpiredResponse(response)) {
        try {
          await this.refresh.refresh();
          return 'retry';
        } catch (error) {
          // Only a refused renewal ends the session; anything else retries after the wait.
          if (!isRenewalRefused(error)) {
            return 'retry';
          }
        }
      }
      this.stop();
      this.session.expire();
      return 'final';
    }
    if (!response.ok || !response.body) {
      return 'retry';
    }

    this.failures = 0;
    this.connectedState.set(true);
    const parser = new SseParser((ms) => (this.retryMs = Math.max(ms, 0)));
    const decoder = new TextDecoder();
    const reader = response.body.getReader();
    for (;;) {
      const { done, value } = await reader.read();
      if (done || !this.running) {
        return 'retry';
      }
      for (const frame of parser.push(decoder.decode(value, { stream: true }))) {
        this.dispatch(frame);
      }
    }
  }

  /** Turns one frame into a ChatEvent. Frames that are not chat events, or are not JSON, are dropped. */
  private dispatch(frame: SseEvent): void {
    if (!frame.event.startsWith('chat.')) {
      return;
    }
    let payload: unknown;
    try {
      payload = JSON.parse(frame.data);
    } catch {
      return;
    }
    if (typeof payload !== 'object' || payload === null) {
      return;
    }
    const fields = payload as Record<string, unknown>;
    this.eventsSubject.next({
      type: frame.event,
      conversationId: text(fields['conversation_id']),
      messageId: text(fields['message_id']),
      userId: text(fields['user_id']),
      seq: typeof fields['seq'] === 'number' ? fields['seq'] : null,
    });
  }
}
