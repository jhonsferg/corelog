import { IssuePriority, IssueStatus, IssueType } from '../models/issue.model';
import { defineMessages } from '../i18n/language.service';

/** Visual category of a status badge. The UI maps each category to a design token. */
export type IssueStatusCategory = 'todo' | 'progress' | 'done';

export interface IssueStatusMeta {
  readonly label: string;
  readonly category: IssueStatusCategory;
}

export interface IssueLabelTexts {
  readonly status: Readonly<Record<IssueStatus, string>>;
  readonly priority: Readonly<Record<IssuePriority, string>>;
  readonly type: Readonly<Record<IssueType, string>>;
}

export const ISSUE_LABEL_MESSAGES = defineMessages<IssueLabelTexts>(
  {
    status: {
      open: 'Abierto',
      in_progress: 'En progreso',
      resolved: 'Resuelto',
      closed: 'Cerrado',
    },
    priority: {
      low: 'Baja',
      medium: 'Media',
      high: 'Alta',
      critical: 'Crítica',
    },
    type: {
      task: 'Tarea',
      bug: 'Error',
      story: 'Historia',
      epic: 'Épica',
      subtask: 'Subtarea',
    },
  },
  {
    status: {
      open: 'Open',
      in_progress: 'In progress',
      resolved: 'Resolved',
      closed: 'Closed',
    },
    priority: {
      low: 'Low',
      medium: 'Medium',
      high: 'High',
      critical: 'Critical',
    },
    type: {
      task: 'Task',
      bug: 'Bug',
      story: 'Story',
      epic: 'Epic',
      subtask: 'Subtask',
    },
  },
);

const STATUS_CATEGORY: Readonly<Record<IssueStatus, IssueStatusCategory>> = {
  open: 'todo',
  in_progress: 'progress',
  resolved: 'done',
  closed: 'done',
};

/** Status labels and visual categories of the legacy statuses, in the given texts. */
export function issueStatusMetaIn(
  texts: IssueLabelTexts = ISSUE_LABEL_MESSAGES.es,
): Readonly<Record<IssueStatus, IssueStatusMeta>> {
  return {
    open: { label: texts.status.open, category: STATUS_CATEGORY.open },
    in_progress: { label: texts.status.in_progress, category: STATUS_CATEGORY.in_progress },
    resolved: { label: texts.status.resolved, category: STATUS_CATEGORY.resolved },
    closed: { label: texts.status.closed, category: STATUS_CATEGORY.closed },
  };
}

export const ISSUE_STATUS_META: Readonly<Record<IssueStatus, IssueStatusMeta>> =
  issueStatusMetaIn();

export const ISSUE_PRIORITY_LABELS: Readonly<Record<IssuePriority, string>> =
  ISSUE_LABEL_MESSAGES.es.priority;

export const ISSUE_TYPE_LABELS: Readonly<Record<IssueType, string>> = ISSUE_LABEL_MESSAGES.es.type;

/** What is needed to label an issue: its server key when the payload carries one, else its id. */
export interface IssueKeyRef {
  readonly id: string;
  readonly key?: string | null;
}

/**
 * Visible key of an issue (for example CORE-12). The server key is used whenever the payload carries
 * it; payloads that only know the identifier fall back to a prefix of the id.
 */
export function issueKeyOf(issue: IssueKeyRef): string {
  return issue.key ? issue.key : `INC-${issue.id.slice(0, 8).toUpperCase()}`;
}

/** Compact key for dense lists: the server key when present, else a shorter prefix of the id. */
export function shortIssueKeyOf(issue: IssueKeyRef): string {
  return issue.key ? issue.key : `INC-${issue.id.slice(0, 6).toUpperCase()}`;
}

/** Visual category of a workflow category (the lozenge calls "in progress" `progress`). */
export function workflowCategoryVisual(
  category: 'todo' | 'in_progress' | 'done',
): IssueStatusCategory {
  return category === 'in_progress' ? 'progress' : category;
}

/** Status name and visual category of an issue: the workflow status when present, else the legacy value. */
export function issueStatusView(
  issue: {
    readonly status: IssueStatus;
    readonly workflowStatus?: {
      readonly name: string;
      readonly category: 'todo' | 'in_progress' | 'done';
    } | null;
  },
  texts: IssueLabelTexts = ISSUE_LABEL_MESSAGES.es,
): IssueStatusMeta {
  if (issue.workflowStatus) {
    return {
      label: issue.workflowStatus.name,
      category: workflowCategoryVisual(issue.workflowStatus.category),
    };
  }
  return issueStatusMetaIn(texts)[issue.status];
}
