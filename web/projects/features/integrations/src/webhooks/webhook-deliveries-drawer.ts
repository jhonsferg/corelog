import { DatePipe } from '@angular/common';
import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
} from '@angular/core';
import {
  NotificationService,
  WebhookApiService,
  asApiError,
  injectMessages,
  type Webhook,
  type WebhookDelivery,
  type WebhookDeliveryStatus,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { SidePanel } from '@corelog/ui/side-panel';
import { ToneTag } from '@corelog/ui/tone-tag';
import { Button } from 'primeng/button';
import { firstValueFrom } from 'rxjs';

import { WEBHOOK_DELIVERIES_MESSAGES } from './webhook-deliveries-drawer.messages';
import {
  DELIVERY_TONES,
  canRedeliver,
  deliveryLabels,
  eventLabel,
  prettyPayload,
} from './webhook-rules';
import { WEBHOOK_RULES_MESSAGES } from './webhook-rules.messages';

type Filter = 'all' | WebhookDeliveryStatus;
type LoadStatus = 'loading' | 'ready' | 'error';

/** Recent deliveries of a webhook: status filter, attempts, answer, readable payload and redelivery. */
@Component({
  selector: 'app-webhook-deliveries-drawer',
  imports: [Button, DatePipe, EmptyState, ErrorState, LoadingSkeleton, SidePanel, ToneTag],
  templateUrl: './webhook-deliveries-drawer.html',
  styleUrl: './webhook-deliveries-drawer.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class WebhookDeliveriesDrawer {
  private readonly api = inject(WebhookApiService);
  private readonly notifications = inject(NotificationService);

  readonly webhook = input<Webhook | null>(null);
  readonly organizationId = input.required<string>();
  readonly closed = output<void>();

  protected readonly status = signal<LoadStatus>('loading');
  protected readonly deliveries = signal<readonly WebhookDelivery[]>([]);
  protected readonly filter = signal<Filter>('all');
  protected readonly expanded = signal<ReadonlySet<string>>(new Set());
  protected readonly busy = signal<string | null>(null);

  protected readonly t = injectMessages(WEBHOOK_DELIVERIES_MESSAGES);
  private readonly rulesTexts = injectMessages(WEBHOOK_RULES_MESSAGES);
  private readonly filterOptions = computed<readonly { value: Filter; label: string }[]>(() => [
    { value: 'all', label: this.t().filterAll },
    { value: 'success', label: this.t().filterSuccess },
    { value: 'failed', label: this.t().filterFailed },
    { value: 'dead', label: this.t().filterDead },
    { value: 'pending', label: this.t().filterPending },
  ]);
  private readonly statusLabels = computed(() => deliveryLabels(this.rulesTexts()));
  protected get filters(): readonly { value: Filter; label: string }[] {
    return this.filterOptions();
  }
  protected get labels(): Readonly<Record<WebhookDeliveryStatus, string>> {
    return this.statusLabels();
  }
  protected readonly tones = DELIVERY_TONES;
  protected readonly canRedeliver = canRedeliver;
  protected eventLabel(value: string): string {
    return eventLabel(value, this.rulesTexts());
  }
  protected readonly prettyPayload = prettyPayload;

  protected readonly visible = computed(() => {
    const filter = this.filter();
    return filter === 'all'
      ? this.deliveries()
      : this.deliveries().filter((d) => d.status === filter);
  });

  constructor() {
    effect(() => {
      const hook = this.webhook();
      if (!hook) return;
      untracked(() => {
        this.filter.set('all');
        this.expanded.set(new Set());
        this.load();
      });
    });
  }

  protected load(): void {
    const hook = this.webhook();
    if (!hook) return;
    this.status.set('loading');
    this.api.deliveries(this.organizationId(), hook.id, 100).subscribe({
      next: (list) => {
        this.deliveries.set(list);
        this.status.set('ready');
      },
      error: () => this.status.set('error'),
    });
  }

  protected toggle(id: string): void {
    this.expanded.update((set) => {
      const next = new Set(set);
      if (!next.delete(id)) next.add(id);
      return next;
    });
  }

  protected async redeliver(delivery: WebhookDelivery): Promise<void> {
    const hook = this.webhook();
    if (!hook || this.busy()) return;
    this.busy.set(delivery.id);
    try {
      const queued = await firstValueFrom(
        this.api.redeliver(this.organizationId(), hook.id, delivery.id),
      );
      this.deliveries.update((list) => [queued, ...list]);
      this.notifications.success(this.t().queued);
    } catch (error) {
      this.notifications.error(asApiError(error));
    } finally {
      this.busy.set(null);
    }
  }
}
