import type { GadgetConfig, GadgetType } from '../models/dashboard-v2.model';

/** Kind of input a configuration field needs. */
export type GadgetFieldKind =
  'number' | 'boolean' | 'select' | 'text' | 'textarea' | 'project' | 'filter' | 'multi';

export interface GadgetFieldOption {
  readonly value: string;
  readonly label: string;
}

export interface GadgetField {
  readonly key: string;
  readonly label: string;
  readonly kind: GadgetFieldKind;
  readonly help?: string;
  readonly min?: number;
  readonly max?: number;
  readonly options?: readonly GadgetFieldOption[];
  /** Placeholder or empty option text of selects. */
  readonly placeholder?: string;
}

export type GadgetCategory = 'issues' | 'charts' | 'activity' | 'other';

export interface GadgetDefinition {
  readonly type: GadgetType;
  readonly label: string;
  readonly description: string;
  readonly category: GadgetCategory;
  /** PrimeIcons class. */
  readonly icon: string;
  readonly defaultConfig: GadgetConfig;
  readonly fields: readonly GadgetField[];
}

export const GADGET_CATEGORY_LABELS: Readonly<Record<GadgetCategory, string>> = {
  issues: 'Issues',
  charts: 'Charts and statistics',
  activity: 'Activity and calendar',
  other: 'Others',
};

export const STAT_FIELD_OPTIONS: readonly GadgetFieldOption[] = [
  { value: 'status', label: 'Status' },
  { value: 'assignee', label: 'Assignee' },
  { value: 'priority', label: 'Priority' },
  { value: 'type', label: 'Type' },
  { value: 'label', label: 'Label' },
  { value: 'project', label: 'Project' },
];

export const ISSUE_COLUMN_OPTIONS: readonly GadgetFieldOption[] = [
  { value: 'key', label: 'Key' },
  { value: 'summary', label: 'Summary' },
  { value: 'status', label: 'Status' },
  { value: 'priority', label: 'Priority' },
  { value: 'type', label: 'Type' },
  { value: 'assignee', label: 'Assignee' },
  { value: 'due', label: 'Vencimiento' },
  { value: 'updated', label: 'Actualizada' },
];

export const FAVORITE_TYPE_OPTIONS: readonly GadgetFieldOption[] = [
  { value: 'project', label: 'Projects' },
  { value: 'filter', label: 'Filters' },
  { value: 'board', label: 'Boards' },
  { value: 'dashboard', label: 'Dashboards' },
  { value: 'issue', label: 'Issues' },
];

const ROWS: GadgetField = {
  key: 'limit',
  label: 'Rows',
  kind: 'number',
  min: 1,
  max: 50,
  help: 'Between 1 and 50.',
};
const GROUPS: GadgetField = {
  key: 'limit',
  label: 'Groups',
  kind: 'number',
  min: 1,
  max: 20,
  help: 'Between 1 and 20.',
};
const PROJECT: GadgetField = {
  key: 'project_id',
  label: 'Project',
  kind: 'project',
  placeholder: 'All my projects',
};
const INCLUDE_DONE: GadgetField = {
  key: 'include_done',
  label: 'Include finished issues',
  kind: 'boolean',
};

/** Gadgets a dashboard can hold, in the order of the catalog. */
export const GADGET_CATALOG: readonly GadgetDefinition[] = [
  {
    type: 'assigned_to_me',
    label: 'Assigned to me',
    description: 'Your open issues, from the newest to the oldest.',
    category: 'issues',
    icon: 'pi-user',
    defaultConfig: { limit: 10, include_done: false },
    fields: [ROWS, INCLUDE_DONE],
  },
  {
    type: 'created_by_me',
    label: 'Created by me',
    description: 'The issues you have created.',
    category: 'issues',
    icon: 'pi-pencil',
    defaultConfig: { limit: 10, include_done: false },
    fields: [ROWS, INCLUDE_DONE],
  },
  {
    type: 'filter_results',
    label: 'Filter results',
    description: 'Issues of a saved filter or a CoreQL query.',
    category: 'issues',
    icon: 'pi-filter',
    defaultConfig: { query: 'statusCategory != done ORDER BY updated DESC', limit: 10 },
    fields: [
      {
        key: 'filter_id',
        label: 'Saved filter',
        kind: 'filter',
        placeholder: 'Use a query',
      },
      {
        key: 'query',
        label: 'CoreQL query',
        kind: 'textarea',
        help: 'Used only when you do not choose a saved filter.',
      },
      { key: 'columns', label: 'Columns', kind: 'multi', options: ISSUE_COLUMN_OPTIONS },
      ROWS,
    ],
  },
  {
    type: 'issue_statistics',
    label: 'Issue statistics',
    description: 'How many issues there are by status, assignee, priority or another field.',
    category: 'charts',
    icon: 'pi-chart-bar',
    defaultConfig: { group_by: 'status', include_done: true, limit: 10 },
    fields: [
      { key: 'group_by', label: 'Group by', kind: 'select', options: STAT_FIELD_OPTIONS },
      PROJECT,
      INCLUDE_DONE,
      GROUPS,
    ],
  },
  {
    type: 'pie',
    label: 'Pie chart',
    description: 'The distribution of issues by a field, as a pie chart.',
    category: 'charts',
    icon: 'pi-chart-pie',
    defaultConfig: { group_by: 'status', include_done: true, limit: 10 },
    fields: [
      { key: 'group_by', label: 'Group by', kind: 'select', options: STAT_FIELD_OPTIONS },
      PROJECT,
      INCLUDE_DONE,
      GROUPS,
    ],
  },
  {
    type: 'two_dimensional',
    label: 'Two-dimensional statistics',
    description: 'A table that crosses two fields, for example status and assignee.',
    category: 'charts',
    icon: 'pi-table',
    defaultConfig: { x_axis: 'status', y_axis: 'assignee', include_done: true, limit: 10 },
    fields: [
      { key: 'x_axis', label: 'Columns', kind: 'select', options: STAT_FIELD_OPTIONS },
      { key: 'y_axis', label: 'Rows', kind: 'select', options: STAT_FIELD_OPTIONS },
      PROJECT,
      INCLUDE_DONE,
      GROUPS,
    ],
  },
  {
    type: 'created_vs_resolved',
    label: 'Created versus resolved',
    description: 'How many issues are created and resolved each day.',
    category: 'charts',
    icon: 'pi-chart-line',
    defaultConfig: { days: 30 },
    fields: [
      PROJECT,
      { key: 'days', label: 'Days', kind: 'number', min: 7, max: 90, help: 'Between 7 and 90.' },
    ],
  },
  {
    type: 'sprint_burndown',
    label: 'Sprint burndown',
    description: 'Remaining work of the active sprint against the ideal line.',
    category: 'charts',
    icon: 'pi-arrow-down-right',
    defaultConfig: {},
    fields: [PROJECT],
  },
  {
    type: 'activity_stream',
    label: 'Recent activity',
    description: 'The latest changes to the issues of your projects.',
    category: 'activity',
    icon: 'pi-history',
    defaultConfig: { limit: 10 },
    fields: [PROJECT, ROWS],
  },
  {
    type: 'calendar_upcoming',
    label: 'Upcoming events',
    description: 'Calendar events, sprint dates and upcoming due dates.',
    category: 'activity',
    icon: 'pi-calendar',
    defaultConfig: { days: 14, limit: 10 },
    fields: [
      {
        key: 'days',
        label: 'Days ahead',
        kind: 'number',
        min: 1,
        max: 60,
        help: 'Between 1 and 60.',
      },
      ROWS,
    ],
  },
  {
    type: 'recent_projects',
    label: 'Recent projects',
    description: 'The projects you have opened recently.',
    category: 'other',
    icon: 'pi-folder-open',
    defaultConfig: { limit: 10 },
    fields: [ROWS],
  },
  {
    type: 'favorites',
    label: 'Favoritos',
    description: 'Projects, filters, boards and dashboards you have starred.',
    category: 'other',
    icon: 'pi-star',
    defaultConfig: { types: [], limit: 10 },
    fields: [
      {
        key: 'types',
        label: 'Types',
        kind: 'multi',
        options: FAVORITE_TYPE_OPTIONS,
        help: 'With none checked, all are shown.',
      },
      ROWS,
    ],
  },
  {
    type: 'text',
    label: 'Texto',
    description: 'A Markdown note: instructions, links or notices for the team.',
    category: 'other',
    icon: 'pi-align-left',
    defaultConfig: { markdown: '' },
    fields: [
      {
        key: 'markdown',
        label: 'Content (Markdown)',
        kind: 'textarea',
        help: 'Up to 10000 characters.',
      },
    ],
  },
];

const BY_TYPE = new Map<GadgetType, GadgetDefinition>(GADGET_CATALOG.map((d) => [d.type, d]));

export function gadgetDefinition(type: GadgetType): GadgetDefinition {
  const found = BY_TYPE.get(type);
  if (!found) throw new Error(`Unknown gadget type: ${type}`);
  return found;
}

/**
 * Configuration to send: nulls and empty strings are dropped for optional ids, and for a filter gadget
 * a saved filter wins over the query (the API accepts only one of them).
 */
export function cleanGadgetConfig(type: GadgetType, config: GadgetConfig): GadgetConfig {
  const cleaned: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(config)) {
    if (value === null || value === undefined) continue;
    if (typeof value === 'string' && value.trim() === '' && key !== 'markdown') continue;
    if (key === 'columns' && Array.isArray(value) && value.length === 0) continue;
    cleaned[key] = typeof value === 'string' && key === 'query' ? value.trim() : value;
  }
  if (type === 'filter_results' && cleaned['filter_id']) delete cleaned['query'];
  return cleaned;
}
