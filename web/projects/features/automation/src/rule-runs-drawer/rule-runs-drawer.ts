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
import { RouterLink } from '@angular/router';
import {
  AutomationApiService,
  injectMessages,
  issuePath,
  type AutomationRule,
  type AutomationRun,
  type AutomationRunStatus,
} from '@corelog/core';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { SidePanel } from '@corelog/ui/side-panel';
import { ToneTag, type Tone } from '@corelog/ui/tone-tag';
import { Button } from 'primeng/button';

import { RULE_RUNS_DRAWER_MESSAGES } from './rule-runs-drawer.messages';

type Filter = 'all' | AutomationRunStatus;
type LoadStatus = 'loading' | 'ready' | 'error';

const TONES: Readonly<Record<AutomationRunStatus, Tone>> = {
  success: 'green',
  skipped: 'neutral',
  failed: 'red',
};

/** Execution history of a rule: status, detail and a link to the issue each run touched. */
@Component({
  selector: 'app-rule-runs-drawer',
  imports: [
    Button,
    DatePipe,
    EmptyState,
    ErrorState,
    LoadingSkeleton,
    RouterLink,
    SidePanel,
    ToneTag,
  ],
  templateUrl: './rule-runs-drawer.html',
  styleUrl: './rule-runs-drawer.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class RuleRunsDrawer {
  private readonly api = inject(AutomationApiService);

  readonly rule = input<AutomationRule | null>(null);
  readonly closed = output<void>();

  protected readonly status = signal<LoadStatus>('loading');
  protected readonly runs = signal<readonly AutomationRun[]>([]);
  protected readonly filter = signal<Filter>('all');
  protected readonly t = injectMessages(RULE_RUNS_DRAWER_MESSAGES);
  private readonly filterOptions = computed<readonly { value: Filter; label: string }[]>(() => [
    { value: 'all', label: this.t().filterAll },
    { value: 'success', label: this.t().filterSuccess },
    { value: 'failed', label: this.t().filterFailed },
    { value: 'skipped', label: this.t().filterSkipped },
  ]);
  private readonly statusLabels = computed<Readonly<Record<AutomationRunStatus, string>>>(() => ({
    success: this.t().statusSuccess,
    skipped: this.t().statusSkipped,
    failed: this.t().statusFailed,
  }));
  protected get filters(): readonly { value: Filter; label: string }[] {
    return this.filterOptions();
  }
  protected get labels(): Readonly<Record<AutomationRunStatus, string>> {
    return this.statusLabels();
  }
  protected readonly tones = TONES;
  protected readonly issuePath = issuePath;

  constructor() {
    effect(() => {
      const rule = this.rule();
      const filter = this.filter();
      if (!rule) return;
      untracked(() => this.load(rule.id, filter));
    });
  }

  protected setFilter(filter: Filter): void {
    this.filter.set(filter);
  }

  protected reload(): void {
    const rule = this.rule();
    if (rule) this.load(rule.id, this.filter());
  }

  private load(id: string, filter: Filter): void {
    this.status.set('loading');
    this.api.runs(id, { status: filter === 'all' ? undefined : filter, limit: 100 }).subscribe({
      next: (runs) => {
        this.runs.set(runs);
        this.status.set('ready');
      },
      error: () => this.status.set('error'),
    });
  }
}
