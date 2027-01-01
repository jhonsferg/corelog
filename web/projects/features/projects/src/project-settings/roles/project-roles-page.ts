import { ChangeDetectionStrategy, Component, computed, inject } from '@angular/core';
import { injectMessages } from '@corelog/core';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Lozenge } from '@corelog/ui/lozenge';
import { Section } from '@corelog/ui/section';

import { ProjectSettingsContext } from '../project-settings-context';
import { ROLE_ORDER } from '../settings-copy';
import { SETTINGS_COPY_MESSAGES } from '../settings-copy.messages';
import { PERMISSION_CATALOG_MESSAGES } from '../permission-catalog.messages';
import { PROJECT_ROLES_PAGE_MESSAGES } from './project-roles-page.messages';
import { summarizeRole } from './roles-summary';

/** What each project role can do, explained from the permission scheme of the project. */
@Component({
  selector: 'app-project-roles-page',
  imports: [Section, Lozenge, LoadingSkeleton, ErrorState],
  templateUrl: './project-roles-page.html',
  styleUrl: './project-roles-page.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProjectRolesPage {
  private readonly context = inject(ProjectSettingsContext);

  protected readonly t = injectMessages(PROJECT_ROLES_PAGE_MESSAGES);
  protected readonly copy = injectMessages(SETTINGS_COPY_MESSAGES);
  protected readonly catalog = injectMessages(PERMISSION_CATALOG_MESSAGES);
  protected readonly scheme = this.context.permissions.scheme;
  protected readonly isDefault = this.context.permissions.isDefault;
  protected readonly failed = computed(() => this.context.permissions.schemeError() !== null);
  protected readonly loading = computed(
    () => this.context.permissions.schemeLoading() && this.scheme() === null,
  );

  protected readonly roles = computed(() => {
    const scheme = this.scheme();
    return scheme ? ROLE_ORDER.map((role) => summarizeRole(scheme, role, this.catalog())) : [];
  });

  protected retry(): void {
    this.context.reloadProjectData();
  }
}
