import {
  ChangeDetectionStrategy,
  Component,
  DestroyRef,
  computed,
  effect,
  inject,
  signal,
} from '@angular/core';
import { RouterOutlet } from '@angular/router';
import {
  CurrentProjectStore,
  Project,
  ProjectAccessVariant,
  projectPath,
  injectMessages,
  leadNameOf,
  projectAccessVariantOf,
  pushRecent,
  useOrgMembersById,
  PROJECT_LEAD_MESSAGES,
} from '@corelog/core';
import { ErrorPage } from '@corelog/ui/error-page';
import { PageContainer } from '@corelog/ui/page-container';
import { ErrorState } from '@corelog/ui/error-state';
import { LoadingSkeleton } from '@corelog/ui/loading-skeleton';
import { Lozenge } from '@corelog/ui/lozenge';
import { ProjectAvatar } from '@corelog/ui/project-avatar';
import { projectCover } from '../project-cover';
import { PROJECTS_PAGE_MESSAGES } from '../projects-page/projects-page.messages';
import { PROJECT_WORKSPACE_MESSAGES } from './project-workspace.messages';

/** Descriptions longer than this show the expand toggle. */
const DESCRIPTION_PREVIEW_CHARS = 70;

type LoadState =
  | { readonly status: 'loading' }
  | { readonly status: 'ready'; readonly project: Project }
  | { readonly status: 'error'; readonly variant: ProjectAccessVariant | null };

/** Shared header of a project: identity. The section navigation lives in the app shell sidebar. Sections render below it. */
@Component({
  selector: 'app-project-workspace',
  imports: [
    PageContainer,
    RouterOutlet,
    ErrorPage,
    ErrorState,
    LoadingSkeleton,
    Lozenge,
    ProjectAvatar,
  ],
  templateUrl: './project-workspace.html',
  styleUrl: './project-workspace.scss',
  changeDetection: ChangeDetectionStrategy.OnPush,
})
export class ProjectWorkspace {
  private readonly current = inject(CurrentProjectStore);

  protected readonly t = injectMessages(PROJECT_WORKSPACE_MESSAGES);
  protected readonly labels = injectMessages(PROJECTS_PAGE_MESSAGES);
  private readonly leadTexts = injectMessages(PROJECT_LEAD_MESSAGES);

  /** Loading, failure or the project, derived from the store read of the route project. */
  protected readonly state = computed<LoadState>(() => {
    const error = this.current.error();
    if (error) {
      return { status: 'error', variant: projectAccessVariantOf(error) };
    }
    const project = this.current.project();
    return project ? { status: 'ready', project } : { status: 'loading' };
  });

  protected readonly project = computed(() => {
    const state = this.state();
    return state.status === 'ready' ? state.project : null;
  });

  /** Access failures replace the whole workspace with the full-page error. */
  protected readonly accessVariant = computed(() => {
    const state = this.state();
    return state.status === 'error' ? state.variant : null;
  });

  protected readonly failed = computed(() => this.state().status === 'error');

  protected readonly descriptionOpen = signal(false);

  protected readonly lead = useOrgMembersById(computed(() => this.project()?.organizationId));

  constructor() {
    // Leaving the project area clears the project and its permissions.
    inject(DestroyRef).onDestroy(() => this.current.reset());

    // Recents: the project once its header has loaded.
    effect(() => {
      const project = this.project();
      if (project) {
        pushRecent({
          kind: 'project',
          id: project.id,
          title: project.name,
          subtitle: project.key,
          link: projectPath(project),
        });
      }
    });
  }

  protected cover(project: Project): string {
    return projectCover(project.color, project.key);
  }

  protected leadName(project: Project): string {
    return leadNameOf(project.leadId, this.lead.members(), this.lead.status(), this.leadTexts());
  }

  protected visibilityLabel(project: Project): string {
    return this.labels().visibility[project.visibility];
  }

  protected typeLabel(project: Project): string {
    return this.labels().type[project.type];
  }

  protected isLongDescription(project: Project): boolean {
    return (
      project.description.length > DESCRIPTION_PREVIEW_CHARS || project.description.includes('\n')
    );
  }

  protected toggleDescription(): void {
    this.descriptionOpen.update((open) => !open);
  }

  protected retry(): void {
    this.current.reload();
  }
}
