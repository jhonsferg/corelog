import type { ProjectTemplate, ProjectType } from '@corelog/core';

/** Where a status of a template sits in the flow; drives the color of its preview chip. */
export type TemplateStatusCategory = 'todo' | 'in_progress' | 'done';

export interface TemplateStatus {
  readonly name: string;
  readonly category: TemplateStatusCategory;
}

/** What a template gives a new project. Mirrors the templates the server applies at creation. */
export interface ProjectTemplateInfo {
  readonly value: ProjectTemplate;
  /** Legacy project type sent with the template. */
  readonly type: ProjectType;
  readonly sprints: boolean;
  readonly icon: string;
  /** Photograph at the top of the card: file name under /images/templates without extension. */
  readonly image: string;
  readonly statuses: readonly TemplateStatus[];
  readonly issueTypes: readonly string[];
}

const STANDARD_STATUSES: readonly TemplateStatus[] = [
  { name: 'Por hacer', category: 'todo' },
  { name: 'En curso', category: 'in_progress' },
  { name: 'En revisión', category: 'in_progress' },
  { name: 'Hecho', category: 'done' },
];

const STANDARD_ISSUE_TYPES = ['Épica', 'Historia', 'Tarea', 'Error', 'Subtarea'];

export const PROJECT_TEMPLATES: readonly ProjectTemplateInfo[] = [
  {
    value: 'scrum',
    type: 'scrum',
    sprints: true,
    icon: 'pi pi-sync',
    image: 'template-scrum',
    statuses: STANDARD_STATUSES,
    issueTypes: STANDARD_ISSUE_TYPES,
  },
  {
    value: 'kanban',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-table',
    image: 'template-kanban',
    statuses: STANDARD_STATUSES,
    issueTypes: STANDARD_ISSUE_TYPES,
  },
  {
    value: 'task_tracking',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-check-square',
    image: 'template-tasks',
    statuses: [
      { name: 'Por hacer', category: 'todo' },
      { name: 'En curso', category: 'in_progress' },
      { name: 'Hecho', category: 'done' },
    ],
    issueTypes: ['Tarea', 'Subtarea'],
  },
  {
    value: 'bug_tracking',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-exclamation-triangle',
    image: 'template-bugs',
    statuses: [
      { name: 'Nuevo', category: 'todo' },
      { name: 'Confirmado', category: 'todo' },
      { name: 'En curso', category: 'in_progress' },
      { name: 'Resuelto', category: 'done' },
      { name: 'Cerrado', category: 'done' },
    ],
    issueTypes: ['Error', 'Regresión', 'Incidencia', 'Mejora'],
  },
];

export function templateInfo(template: ProjectTemplate): ProjectTemplateInfo {
  return PROJECT_TEMPLATES.find((item) => item.value === template) ?? PROJECT_TEMPLATES[0];
}
