import { WorkflowRule } from '../models/workflow.model';

export type RuleKind = 'condition' | 'validator' | 'postFunction';

export interface RuleOption {
  readonly value: string;
  readonly label: string;
}

/** Kind of control that edits one parameter of a rule. */
export type RuleParamControl =
  'roles' | 'permission' | 'field' | 'text' | 'textarea' | 'assignTarget' | 'resolution';

export interface RuleParamSpec {
  readonly key: string;
  readonly label: string;
  readonly control: RuleParamControl;
  readonly help?: string;
  readonly placeholder?: string;
}

export interface RuleSpec {
  readonly type: string;
  readonly kind: RuleKind;
  readonly label: string;
  readonly description: string;
  readonly params: readonly RuleParamSpec[];
}

export const PROJECT_ROLE_OPTIONS: readonly RuleOption[] = [
  { value: 'lead', label: 'Lead' },
  { value: 'contributor', label: 'Contributor' },
  { value: 'viewer', label: 'Viewer' },
];

export const ASSIGN_TARGET_OPTIONS: readonly RuleOption[] = [
  { value: 'reporter', label: 'Whoever reported the issue' },
  { value: 'current_user', label: 'Whoever runs the transition' },
  { value: 'lead', label: 'The project lead' },
  { value: 'unassigned', label: 'Nobody (unassigned)' },
];

export const PERMISSION_OPTIONS: readonly RuleOption[] = [
  { value: 'edit_issue', label: 'Edit issues' },
  { value: 'assign_issue', label: 'Assign issues' },
  { value: 'transition_issue', label: 'Change status' },
  { value: 'comment_issue', label: 'Comment' },
  { value: 'move_cards', label: 'Move cards' },
  { value: 'manage_sprints', label: 'Gestionar sprints' },
  { value: 'manage_workflow', label: 'Manage the workflow' },
  { value: 'manage_members', label: 'Manage members' },
  { value: 'edit_project', label: 'Edit the project' },
];

/** Value of the "done" resolution that the server maps to the organization default. */
export const DEFAULT_DONE_RESOLUTION = 'done';

/** Standard fields a transition may ask for, besides the custom ones (`cf_` plus 32 hex digits). */
export const STANDARD_FIELD_OPTIONS: readonly RuleOption[] = [
  { value: 'story_points', label: 'Story points' },
  { value: 'due_date', label: 'Due date' },
  { value: 'start_date', label: 'Start date' },
  { value: 'flagged', label: 'Flagged' },
];

const FIELD_PARAM: RuleParamSpec = {
  key: 'field',
  label: 'Field',
  control: 'field',
  help: 'A standard field or a custom field (cf_…).',
};

/** Typed registry of every rule the engine understands. The editor builds its forms from it. */
export const RULE_SPECS: readonly RuleSpec[] = [
  {
    type: 'user_in_role',
    kind: 'condition',
    label: 'The actor has a role',
    description: 'Only people with one of the checked roles see the transition.',
    params: [{ key: 'roles', label: 'Allowed roles', control: 'roles' }],
  },
  {
    type: 'is_assignee',
    kind: 'condition',
    label: 'The actor is the assignee',
    description: 'Only the person assigned to the issue can run it.',
    params: [],
  },
  {
    type: 'is_reporter',
    kind: 'condition',
    label: 'The actor reported the issue',
    description: 'Only the person who reported the issue can run it.',
    params: [],
  },
  {
    type: 'permission',
    kind: 'condition',
    label: 'The actor has a permission',
    description: 'Requires a project permission.',
    params: [{ key: 'permission', label: 'Permission', control: 'permission' }],
  },
  {
    type: 'field_equals',
    kind: 'condition',
    label: 'A field has a value',
    description: 'The transition is only available if the field has the given value.',
    params: [FIELD_PARAM, { key: 'value', label: 'Value', control: 'text' }],
  },
  {
    type: 'required_field',
    kind: 'validator',
    label: 'A field is required',
    description: 'Asks for a value of the field before changing status.',
    params: [FIELD_PARAM],
  },
  {
    type: 'comment_required',
    kind: 'validator',
    label: 'Require a comment',
    description: 'The actor must write a comment.',
    params: [],
  },
  {
    type: 'resolution_required',
    kind: 'validator',
    label: 'Require a resolution',
    description: 'The actor must choose a resolution.',
    params: [],
  },
  {
    type: 'subtasks_done',
    kind: 'validator',
    label: 'Subtasks completed',
    description: 'All subtasks must be in a status of the Done category.',
    params: [],
  },
  {
    type: 'assignee_set',
    kind: 'validator',
    label: 'Require an assignee',
    description: 'The issue must have an assignee or one will be requested.',
    params: [],
  },
  {
    type: 'set_resolution',
    kind: 'postFunction',
    label: 'Set the resolution',
    description: 'Sets the issue resolution when the transition runs.',
    params: [{ key: 'resolution', label: 'Resolution', control: 'resolution' }],
  },
  {
    type: 'clear_resolution',
    kind: 'postFunction',
    label: 'Clear the resolution',
    description: 'Removes the resolution, for example on reopening.',
    params: [],
  },
  {
    type: 'assign',
    kind: 'postFunction',
    label: 'Assign the issue',
    description: 'Changes the assignee when the transition runs.',
    params: [{ key: 'to', label: 'Asignar a', control: 'assignTarget' }],
  },
  {
    type: 'set_field',
    kind: 'postFunction',
    label: 'Set the value of a field',
    description: 'Writes a fixed value into a field.',
    params: [FIELD_PARAM, { key: 'value', label: 'Value', control: 'text' }],
  },
  {
    type: 'add_comment',
    kind: 'postFunction',
    label: 'Add a comment',
    description: 'Leaves an automatic comment on the issue.',
    params: [
      {
        key: 'text',
        label: 'Comment text',
        control: 'textarea',
        help: 'At most 2000 characters.',
      },
    ],
  },
  {
    type: 'emit',
    kind: 'postFunction',
    label: 'Emit an event',
    description: 'Publishes a named event for the automations.',
    params: [
      {
        key: 'event',
        label: 'Event name',
        control: 'text',
        placeholder: 'issue.reviewed',
        help: 'Lowercase letters, numbers and underscores separated by dots.',
      },
    ],
  },
];

export function specsOfKind(kind: RuleKind): readonly RuleSpec[] {
  return RULE_SPECS.filter((spec) => spec.kind === kind);
}

export function ruleSpec(type: string): RuleSpec | undefined {
  return RULE_SPECS.find((spec) => spec.type === type);
}

/** New rule of a type with the default value of every parameter. */
export function newRule(type: string): WorkflowRule {
  const spec = ruleSpec(type);
  const params: Record<string, unknown> = {};
  for (const param of spec?.params ?? []) {
    if (param.control === 'roles') params[param.key] = ['lead'];
    else if (param.control === 'permission') params[param.key] = 'edit_issue';
    else if (param.control === 'assignTarget') params[param.key] = 'current_user';
    else if (param.control === 'resolution') params[param.key] = DEFAULT_DONE_RESOLUTION;
    else params[param.key] = '';
  }
  return { type, params };
}

/** Name of a field for display: standard fields by name, custom ones as "Custom field". */
export function fieldLabel(field: string): string {
  const standard = STANDARD_FIELD_OPTIONS.find((option) => option.value === field);
  if (standard) return standard.label;
  return field.startsWith('cf_') ? 'Custom field' : field;
}

function optionLabel(options: readonly RuleOption[], value: unknown): string {
  return options.find((option) => option.value === value)?.label ?? String(value ?? '');
}

/** One-line description of a rule with its parameters, for tables and chips. */
export function describeRule(rule: WorkflowRule): string {
  const spec = ruleSpec(rule.type);
  const label = spec?.label ?? rule.type;
  const params = rule.params;
  switch (rule.type) {
    case 'user_in_role': {
      const roles = Array.isArray(params['roles']) ? (params['roles'] as string[]) : [];
      return `${label}: ${roles.map((role) => optionLabel(PROJECT_ROLE_OPTIONS, role)).join(', ')}`;
    }
    case 'permission':
      return `${label}: ${optionLabel(PERMISSION_OPTIONS, params['permission'])}`;
    case 'field_equals':
    case 'set_field':
      return `${label}: ${fieldLabel(String(params['field'] ?? ''))} = ${String(params['value'] ?? '')}`;
    case 'required_field':
      return `${label}: ${fieldLabel(String(params['field'] ?? ''))}`;
    case 'assign':
      return `${label}: ${optionLabel(ASSIGN_TARGET_OPTIONS, params['to'])}`;
    case 'emit':
      return `${label}: ${String(params['event'] ?? '')}`;
    default:
      return label;
  }
}

/** Client-side check of a rule form: a Spanish message for the first missing parameter, or null. */
export function ruleFieldError(rule: WorkflowRule): string | null {
  const spec = ruleSpec(rule.type);
  if (!spec) return 'Unknown rule type.';
  for (const param of spec.params) {
    const value = rule.params[param.key];
    if (param.control === 'roles') {
      if (!Array.isArray(value) || value.length === 0) return 'Choose at least one role.';
    } else if (typeof value !== 'string' || value.trim() === '') {
      if (param.control !== 'text' || spec.type !== 'field_equals') {
        return `Enter "${param.label.toLowerCase()}".`;
      }
    }
  }
  return null;
}
