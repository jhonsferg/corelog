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
  readonly label: string;
  readonly description: string;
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
  { name: 'To Do', category: 'todo' },
  { name: 'In Progress', category: 'in_progress' },
  { name: 'In Review', category: 'in_progress' },
  { name: 'Done', category: 'done' },
];

const STANDARD_ISSUE_TYPES = ['Epic', 'Story', 'Task', 'Error', 'Subtask'];

export const PROJECT_TEMPLATES: readonly ProjectTemplateInfo[] = [
  {
    value: 'scrum',
    label: 'Scrum',
    description: 'Backlog, sprints and board for teams that plan in iterations.',
    type: 'scrum',
    sprints: true,
    icon: 'pi pi-sync',
    image: 'template-scrum',
    statuses: STANDARD_STATUSES,
    issueTypes: STANDARD_ISSUE_TYPES,
  },
  {
    value: 'kanban',
    label: 'Kanban',
    description: 'Continuous flow board, without sprints.',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-table',
    image: 'template-kanban',
    statuses: STANDARD_STATUSES,
    issueTypes: STANDARD_ISSUE_TYPES,
  },
  {
    value: 'task_tracking',
    label: 'Task tracking',
    description: 'Simple three-status flow for task lists, without sprints.',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-check-square',
    image: 'template-tasks',
    statuses: [
      { name: 'To Do', category: 'todo' },
      { name: 'In Progress', category: 'in_progress' },
      { name: 'Done', category: 'done' },
    ],
    issueTypes: ['Task', 'Subtask'],
  },
  {
    value: 'bug_tracking',
    label: 'Bug tracking',
    description: 'Types focused on bugs and a five-status flow.',
    type: 'kanban',
    sprints: false,
    icon: 'pi pi-exclamation-triangle',
    image: 'template-bugs',
    statuses: [
      { name: 'New', category: 'todo' },
      { name: 'Confirmed', category: 'todo' },
      { name: 'In Progress', category: 'in_progress' },
      { name: 'Resolved', category: 'done' },
      { name: 'Closed', category: 'done' },
    ],
    issueTypes: ['Error', 'Regression', 'Issue', 'Improvement'],
  },
];

export const TEMPLATE_LABELS: Readonly<Record<ProjectTemplate, string>> = {
  scrum: 'Scrum',
  kanban: 'Kanban',
  task_tracking: 'Task tracking',
  bug_tracking: 'Bug tracking',
};

export function templateInfo(template: ProjectTemplate): ProjectTemplateInfo {
  return PROJECT_TEMPLATES.find((item) => item.value === template) ?? PROJECT_TEMPLATES[0];
}
