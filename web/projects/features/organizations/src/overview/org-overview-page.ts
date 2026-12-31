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
  LanguageService,
  ORGANIZATION_ID_PROVIDER,
  OrganizationApiService,
  OrganizationStore,
  ProjectApiService,
  TeamApiService,
  injectMessages,
  type AuditEntry,
} from '@corelog/core';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { Section } from '@corelog/ui/section';
import { StatTile } from '@corelog/ui/stat-tile';
import { firstValueFrom } from 'rxjs';

import { relativeTimeLabel } from '../platform/platform-format';
import {
  ORG_OVERVIEW_PAGE_MESSAGES,
  OrgOverviewShortcutKey,
} from './org-overview-page.messages';

interface Shortcut {
  readonly key: OrgOverviewShortcutKey;
  readonly path: string;
  readonly icon: string;
  readonly platform?: boolean;
}

/** Pages of the administration area, as the overview offers them. */
const SHORTCUTS: readonly Shortcut[] = [
  { key: 'settings', path: '/organization/settings', icon: 'pi pi-cog' },
  { key: 'members', path: '/organization/members', icon: 'pi pi-users' },
  { key: 'invitations', path: '/organization/invitations', icon: 'pi pi-envelope' },
  { key: 'catalogs', path: '/organization/catalogs', icon: 'pi pi-tags' },
  { key: 'customFields', path: '/organization/custom-fields', icon: 'pi pi-list' },
  { key: 'statuses', path: '/organization/statuses', icon: 'pi pi-sitemap' },
  { key: 'notifications', path: '/organization/notifications', icon: 'pi pi-bell' },
  { key: 'audit', path: '/organization/audit', icon: 'pi pi-shield' },
  { key: 'legal', path: '/organization/legal', icon: 'pi pi-file', platform: true },
  {
    key: 'platformAudit',
    path: '/organization/platform-audit',
    icon: 'pi pi-shield',
    platform: true,
  },
  { key: 'emailOutbox', path: '/organization/email-outbox', icon: 'pi pi-send', platform: true },
  { key: 'jobs', path: '/organization/jobs', icon: 'pi pi-clock', platform: true },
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
  private readonly language = inject(LanguageService).language;

  protected readonly t = injectMessages(ORG_OVERVIEW_PAGE_MESSAGES);

  /** `undefined` while loading, `null` when the number could not be read. */
  protected readonly members = signal<Count>(undefined);
  protected readonly pendingInvitations = signal<Count>(undefined);
  protected readonly projects = signal<Count>(undefined);
  protected readonly teams = signal<Count>(undefined);
  protected readonly recent = signal<readonly AuditEntry[] | null | undefined>(undefined);
  protected readonly now = signal(new Date());

  protected readonly name = computed(
    () => this.organizations.currentOrg()?.name ?? this.t().organizationFallback,
  );
  protected readonly ready = computed(
    () =>
      this.members() !== undefined && this.projects() !== undefined && this.recent() !== undefined,
  );
  protected readonly shortcuts = computed(() => {
    const labels = this.t().shortcuts;
    return SHORTCUTS.filter((shortcut) => !shortcut.platform || this.auth.isPlatformAdmin()).map(
      (shortcut) => ({
        path: shortcut.path,
        icon: shortcut.icon,
        label: labels[shortcut.key].label,
        hint: labels[shortcut.key].hint,
      }),
    );
  });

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
    return relativeTimeLabel(iso, this.language(), this.now());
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
