import { defineMessages } from '../i18n/language.service';
import type { Project } from '../models';
import { ProjectRef, ProjectSection, projectPath } from './project-paths';

/** One entry of the navigation of a project (sidebar or tabs). `path` is a router path. */
export interface ProjectNavItem {
  readonly key: ProjectSection;
  readonly label: string;
  readonly path: string;
}

interface ProjectNavDefinition {
  readonly key: ProjectSection;
  /** Permission the caller needs to see the entry. */
  readonly permission: string;
  /** Only projects with sprints (scrum template) list the entry. */
  readonly scrumOnly?: boolean;
}

/** Order of the entries. Sections added to the project area are listed here. */
/** Labels of the project navigation entries, by section. */
export const PROJECT_NAV_MESSAGES = defineMessages<Readonly<Record<ProjectSection, string>>>(
  {
    board: 'Tablero',
    backlog: 'Backlog',
    sprints: 'Sprints',
    calendar: 'Calendario',
    roadmap: 'Hoja de ruta',
    reports: 'Reportes',
    settings: 'Configuración',
  },
  {
    board: 'Board',
    backlog: 'Backlog',
    sprints: 'Sprints',
    calendar: 'Calendar',
    roadmap: 'Roadmap',
    reports: 'Reports',
    settings: 'Settings',
  },
);

const PROJECT_NAV: readonly ProjectNavDefinition[] = [
  { key: 'board', permission: 'browse_project' },
  { key: 'backlog', permission: 'browse_project', scrumOnly: true },
  { key: 'sprints', permission: 'browse_project', scrumOnly: true },
  { key: 'calendar', permission: 'browse_project' },
  { key: 'roadmap', permission: 'browse_project' },
  { key: 'reports', permission: 'view_reports' },
  { key: 'settings', permission: 'edit_project' },
];

/** Whether the project has sprints: the scrum template, or the legacy scrum type when no template is set. */
export function hasSprints(project: Pick<Project, 'template' | 'type'>): boolean {
  return (project.template ?? project.type) === 'scrum';
}

/**
 * Navigation entries of a project: Backlog and Sprints only for scrum projects, and only the entries
 * whose permission `can` grants, labelled in `labels` (Spanish by default). Pure: the project shell
 * passes `CurrentProjectStore.can`.
 */
export function buildProjectNav(
  project: ProjectRef & Pick<Project, 'template' | 'type'>,
  can: (permission: string) => boolean,
  labels: Readonly<Record<ProjectSection, string>> = PROJECT_NAV_MESSAGES.es,
): ProjectNavItem[] {
  const scrum = hasSprints(project);
  return PROJECT_NAV.filter((item) => (!item.scrumOnly || scrum) && can(item.permission)).map(
    (item) => ({ key: item.key, label: labels[item.key], path: projectPath(project, item.key) }),
  );
}
