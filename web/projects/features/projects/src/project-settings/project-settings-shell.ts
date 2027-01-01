import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { RouterLink, RouterLinkActive, RouterOutlet } from '@angular/router';
import { CurrentProjectStore, injectMessages, projectPath } from '@corelog/core';
import { ErrorPage } from '@corelog/ui/error-page';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { PageContainer } from '@corelog/ui/page-container';
import { PageHeader } from '@corelog/ui/page-header';
import { Message } from 'primeng/message';

import { ProjectSettingsContext } from './project-settings-context';
import { PROJECT_SETTINGS_SHELL_MESSAGES } from './project-settings-shell.messages';

type SectionPath = keyof typeof PROJECT_SETTINGS_SHELL_MESSAGES.es.sections;

interface SettingsSection {
  readonly path: SectionPath;
  readonly label: string;
  readonly icon: string;
  readonly danger?: boolean;
}

/** Sections of the settings area, in navigation order; the labels come from the language in use. */
const SETTINGS_SECTION_KEYS: readonly {
  readonly path: SectionPath;
  readonly icon: string;
  readonly danger?: boolean;
}[] = [
  { path: 'details', icon: 'pi pi-pencil' },
  { path: 'access', icon: 'pi pi-users' },
  { path: 'roles', icon: 'pi pi-id-card' },
  { path: 'permissions', icon: 'pi pi-lock' },
  { path: 'issue-types', icon: 'pi pi-tags' },
  { path: 'versions', icon: 'pi pi-box' },
  { path: 'components', icon: 'pi pi-th-large' },
  { path: 'fields', icon: 'pi pi-list' },
  { path: 'workflow', icon: 'pi pi-sitemap' },
  { path: 'notifications', icon: 'pi pi-bell' },
  { path: 'automation', icon: 'pi pi-bolt' },
  { path: 'integrations', icon: 'pi pi-link' },
  { path: 'import', icon: 'pi pi-upload' },
  { path: 'export', icon: 'pi pi-download' },
  { path: 'danger', icon: 'pi pi-exclamation-triangle', danger: true },
];

/**
 * Frame of the project settings: title, notices that apply to every section and the section menu.
 * Only people who work in the project reach it; observers and outsiders see the forbidden state.
 */
@Component({
  selector: 'app-project-settings-shell',
  imports: [
    RouterLink,
    RouterLinkActive,
    RouterOutlet,
    PageContainer,
    PageHeader,
    ErrorPage,
    LoadingSkeleton,
    Message,
  ],
  providers: [ProjectSettingsContext],
  templateUrl: './project-settings-shell.html',
  styleUrl: './project-settings-shell.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProjectSettingsShell {
  private readonly current = inject(CurrentProjectStore);
  protected readonly context = inject(ProjectSettingsContext);

  protected readonly t = injectMessages(PROJECT_SETTINGS_SHELL_MESSAGES);

  protected readonly sections = computed<SettingsSection[]>(() =>
    SETTINGS_SECTION_KEYS.map((section) => ({
      ...section,
      label: this.t().sections[section.path],
    })),
  );

  protected readonly loaded = computed(
    () => this.current.project() !== null && this.current.permissionsLoaded(),
  );

  /** Leads, people who manage members and contributors open the area; the rest has no business here. */
  protected readonly allowed = computed(
    () =>
      this.context.canEdit() ||
      this.context.canManageMembers() ||
      this.context.role() === 'lead' ||
      this.context.role() === 'contributor',
  );

  protected readonly readOnly = computed(
    () => !this.context.canEdit() && !this.context.canManageMembers(),
  );

  protected linkOf(section: SettingsSection): string {
    const project = this.current.project();
    return project ? projectPath(project, `settings/${section.path}`) : '.';
  }
}
