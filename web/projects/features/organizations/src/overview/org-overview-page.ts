import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  signal,
  untracked,
} from '@angular/core';
import { RouterLink } from '@angular/router';
import {
  AuditApiService,
  AuthStore,
  ORGANIZATION_ID_PROVIDER,
  OrganizationApiService,
  OrganizationStore,
  ProjectApiService,
  TeamApiService,
  type AuditEntry,
} from '@corelog/core';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { Section } from '@corelog/ui/section';
import { StatTile } from '@corelog/ui/stat-tile';
import { firstValueFrom } from 'rxjs';

import { relativeTimeLabel } from '../platform/platform-format';

interface Shortcut {
  readonly path: string;
  readonly label: string;
  readonly hint: string;
  readonly icon: string;
  readonly platform?: boolean;
}

/** Pages of the administration area, as the overview offers them. */
const SHORTCUTS: readonly Shortcut[] = [
  {
    path: '/organization/settings',
    label: 'Settings',
    hint: 'Name, logo, policies and time zone.',
    icon: 'pi pi-cog',
  },
  {
    path: '/organization/members',
    label: 'Members',
    hint: 'Roles and access of people.',
    icon: 'pi pi-users',
  },
  {
    path: '/organization/invitations',
    label: 'Invitations',
    hint: 'Invite more people and review the pending ones.',
    icon: 'pi pi-envelope',
  },
  {
    path: '/organization/catalogs',
    label: 'Types, priorities and resolutions',
    hint: 'Issue catalogs.',
    icon: 'pi pi-tags',
  },
  {
    path: '/organization/custom-fields',
    label: 'Custom fields',
    hint: 'Extra data for your issues.',
    icon: 'pi pi-list',
  },
  {
    path: '/organization/statuses',
    label: 'Statuses',
    hint: 'Statuses available in the workflows.',
    icon: 'pi pi-sitemap',
  },
  {
    path: '/organization/notifications',
    label: 'Notifications',
    hint: 'Default notices of the projects.',
    icon: 'pi pi-bell',
  },
  {
    path: '/organization/audit',
    label: 'Audit',
    hint: 'Who did what and when.',
    icon: 'pi pi-shield',
  },
  {
    path: '/organization/legal',
    label: 'Legal documents',
    hint: 'Policies and terms people accept.',
    icon: 'pi pi-file',
    platform: true,
  },
  {
    path: '/organization/platform-audit',
    label: 'Platform audit',
    hint: 'Record of the whole platform.',
    icon: 'pi pi-shield',
    platform: true,
  },
  {
    path: '/organization/email-outbox',
    label: 'Mail queue',
    hint: 'Outgoing emails and retries.',
    icon: 'pi pi-send',
    platform: true,
  },
  {
    path: '/organization/jobs',
    label: 'Scheduled jobs',
    hint: 'Automatic tasks and their last run.',
    icon: 'pi pi-clock',
    platform: true,
  },
];

type Count = number | null | undefined;

/** Landing of the organization administration: numbers, pending work, recent activity and shortcuts. */
@Component({
  selector: 'app-org-overview-page',
  imports: [PageContainer, PageHeader, RouterLink, Section, StatTile],
  templateUrl: './org-overview-page.html',
  styleUrl: './org-overview-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class OrgOverviewPage {
  private readonly organizationId = inject(ORGANIZATION_ID_PROVIDER);
  private readonly organizations = inject(OrganizationStore);
  private readonly organizationApi = inject(OrganizationApiService);
  private readonly projectApi = inject(ProjectApiService);
  private readonly teamApi = inject(TeamApiService);
  private readonly auditApi = inject(AuditApiService);
  private readonly auth = inject(AuthStore);

  /** `undefined` while loading, `null` when the number could not be read. */
  protected readonly members = signal<Count>(undefined);
  protected readonly pendingInvitations = signal<Count>(undefined);
  protected readonly projects = signal<Count>(undefined);
  protected readonly teams = signal<Count>(undefined);
  protected readonly recent = signal<readonly AuditEntry[] | null | undefined>(undefined);
  protected readonly now = signal(new Date());

  protected readonly name = computed(() => this.organizations.currentOrg()?.name ?? 'Organization');
  protected readonly ready = computed(
    () =>
      this.members() !== undefined && this.projects() !== undefined && this.recent() !== undefined,
  );
  protected readonly shortcuts = computed(() =>
    SHORTCUTS.filter((shortcut) => !shortcut.platform || this.auth.isPlatformAdmin()),
  );

  constructor() {
    effect(() => {
      const organization = this.organizationId();
      untracked(() => {
        if (organization) void this.load(organization);
      });
    });
  }

  protected display(value: Count): string {
    if (value === undefined) return '...';
    return value === null ? '-' : String(value);
  }

  protected ago(iso: string): string {
    return relativeTimeLabel(iso, this.now());
  }

  private async load(organization: string): Promise<void> {
    this.now.set(new Date());
    const read = async <T>(source: Promise<T>): Promise<T | null> => {
      try {
        return await source;
      } catch {
        return null;
      }
    };
    const [members, invitations, projects, teams, audit] = await Promise.all([
      read(firstValueFrom(this.organizationApi.listMembers(organization, { silent: true }))),
      read(firstValueFrom(this.organizationApi.listInvitations(organization, 'pending'))),
      read(firstValueFrom(this.projectApi.listPage({ page: 1 }))),
      read(firstValueFrom(this.teamApi.list())),
      read(
        firstValueFrom(
          this.auditApi.list(
            { kind: 'organization', organizationId: organization },
            {},
            { limit: 5 },
          ),
        ),
      ),
    ]);
    this.members.set(members ? members.length : null);
    this.pendingInvitations.set(invitations ? invitations.length : null);
    this.projects.set(projects ? projects.meta.total : null);
    this.teams.set(teams ? teams.length : null);
    this.recent.set(audit ? audit.entries.slice(0, 5) : null);
  }
}
