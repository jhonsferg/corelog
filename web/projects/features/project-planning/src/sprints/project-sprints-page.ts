import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  inject,
  signal,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  AgileSprint,
  CurrentProjectStore,
  OrganizationStore,
  SprintApiService,
  SprintPlanStore,
  SprintStatus,
  VelocityPoint,
  connectLiveReload,
  injectMessages,
  projectAccessVariantOf,
  projectPath,
} from '@corelog/core';
import { ArchivedNotice } from '@corelog/ui/archived-notice';
import { ChartCard, ChartCardSeries, ChartTable } from '@corelog/ui/chart-card';
import { EmptyState } from '@corelog/ui/empty-state';
import { ErrorPage } from '@corelog/ui/error-page';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Lozenge } from '@corelog/ui/lozenge';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { Subscription } from 'rxjs';

import { SPRINT_STATUS_TONES, formatPoints, sprintDatesOf } from '../shared/planning-format';
import { PLANNING_FORMAT_MESSAGES } from '../shared/planning-format.messages';
import { trackProjectScope } from '../shared/project-scope';

import { PROJECT_SPRINTS_PAGE_MESSAGES } from './project-sprints-page.messages';

interface SprintGroup {
  readonly status: SprintStatus;
  readonly title: string;
  readonly sprints: readonly AgileSprint[];
}

/**
 * Sprints of the project in three groups (active, planned, closed), each with its dates, goal and points, and
 * a link to its report. Planning itself happens in the backlog.
 */
@Component({
  selector: 'app-project-sprints-page',
  imports: [
    ArchivedNotice,
    ChartCard,
    EmptyState,
    ErrorPage,
    ErrorState,
    LoadingSkeleton,
    Lozenge,
    PageContainer,
    PageHeader,
    RouterLink,
  ],
  templateUrl: './project-sprints-page.html',
  styleUrl: './project-sprints-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProjectSprintsPage {
  private readonly store = inject(SprintPlanStore);
  private readonly velocityApi = inject(SprintApiService);
  private readonly current = inject(CurrentProjectStore);
  private readonly destroyRef = inject(DestroyRef);
  private readonly organizations = inject(OrganizationStore);
  private velocityRead: Subscription | null = null;

  protected readonly t = injectMessages(PROJECT_SPRINTS_PAGE_MESSAGES);
  private readonly planning = injectMessages(PLANNING_FORMAT_MESSAGES);
  protected get loadErrorMessage(): string {
    return this.t().loadError;
  }
  protected readonly velocity = signal<readonly VelocityPoint[]>([]);

  protected readonly scope = trackProjectScope(this.current, this.destroyRef, (projectId) => {
    this.load(projectId);
  });

  constructor() {
    // Changes of the project's issues read the sprints and the velocity again, in the background.
    const organizationId = this.organizations.currentOrgId();
    if (organizationId) {
      connectLiveReload({
        organizationId,
        relevant: (change) =>
          change.type.startsWith('issue.') && change.projectId === this.current.projectId(),
        reload: () => {
          const projectId = this.current.projectId();
          if (projectId) this.load(projectId);
        },
        busy: () => this.store.sprints.loading(),
      });
    }
    this.destroyRef.onDestroy(() => this.velocityRead?.unsubscribe());
  }

  private readonly failure = computed(() => this.scope.accessError() ?? this.store.sprints.error());
  protected readonly accessVariant = computed(() => projectAccessVariantOf(this.failure()));
  protected readonly failed = computed(() => this.failure() !== null);
  protected readonly ready = computed(
    () => this.store.sprints.value() !== undefined && !this.failed(),
  );

  protected readonly groups = computed<SprintGroup[]>(() => {
    const sprints = this.store.sprints.value() ?? [];
    const labels = this.t().groups;
    const order: [SprintStatus, string][] = [
      ['active', labels.active],
      ['planned', labels.planned],
      ['closed', labels.closed],
    ];
    return order
      .map(([status, title]) => ({
        status,
        title,
        sprints: sprints.filter((sprint) => sprint.status === status),
      }))
      .filter((group) => group.sprints.length > 0);
  });
  protected readonly isEmpty = computed(() => (this.store.sprints.value()?.length ?? 0) === 0);

  protected readonly velocityLabels = computed(() => this.velocity().map((point) => point.name));
  protected readonly velocitySeries = computed<ChartCardSeries[]>(() => [
    { label: this.t().velocitySeries, data: this.velocity().map((point) => point.points) },
  ]);
  protected readonly velocityTable = computed<ChartTable>(() => ({
    headers: this.t().velocityHeaders,
    rows: this.velocity().map((point) => [point.name, point.points]),
  }));

  protected readonly backlogPath = computed(() => this.pathOf('backlog'));
  protected readonly boardPath = computed(() => this.pathOf('board'));

  protected statusLabel(status: SprintStatus): string {
    return this.planning().sprintStatus[status];
  }

  protected tone(status: SprintStatus): (typeof SPRINT_STATUS_TONES)[SprintStatus] {
    return SPRINT_STATUS_TONES[status];
  }

  protected dates(sprint: AgileSprint): string {
    return sprintDatesOf(sprint, this.planning());
  }

  protected points(sprint: AgileSprint): string {
    const planning = this.planning();
    if (sprint.status === 'closed') {
      const done = formatPoints(sprint.completedPoints ?? 0, planning);
      const committed = formatPoints(sprint.committedPoints ?? 0, planning);
      return this.t().closedPoints(done, committed);
    }
    return sprint.committedPoints !== null
      ? this.t().committedPoints(formatPoints(sprint.committedPoints, planning))
      : '';
  }

  protected reportPath(sprint: AgileSprint): string {
    return this.pathOf(`sprints/${sprint.id}/report`);
  }

  protected retry(): void {
    this.scope.reload();
  }

  /** Reads the sprints and the velocity of the project. A read that is still running is replaced. */
  private load(projectId: string): void {
    this.store.loadSprints(projectId);
    this.velocityRead?.unsubscribe();
    this.velocityRead = this.velocityApi.velocity(projectId).subscribe({
      next: (points) => this.velocity.set([...points].reverse()),
      error: () => this.velocity.set([]),
    });
  }

  private pathOf(section: string): string {
    const project = this.current.project();
    return project ? projectPath(project, section) : '/';
  }
}
