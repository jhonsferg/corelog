import type {
  AutomationAction,
  AutomationActionType,
  AutomationCondition,
  AutomationConditionType,
  AutomationRuleDraft,
  AutomationTrigger,
  AutomationTriggerType,
} from '@corelog/core';

export interface Choice<T extends string = string> {
  readonly value: T;
  readonly label: string;
}

export const TRIGGER_CHOICES: readonly Choice<AutomationTriggerType>[] = [
  { value: 'issue_created', label: 'An issue is created' },
  { value: 'issue_updated', label: 'An issue is updated' },
  { value: 'issue_transitioned', label: 'An issue changes status' },
  { value: 'comment_added', label: 'A comment is added' },
  { value: 'sprint_started', label: 'A sprint starts' },
  { value: 'sprint_completed', label: 'A sprint ends' },
  { value: 'scheduled', label: 'Every so often' },
];

export const CONDITION_CHOICES: readonly Choice<AutomationConditionType>[] = [
  { value: 'field_equals', label: 'A field has a value' },
  { value: 'field_in', label: 'A field is one of several values' },
  { value: 'issue_type', label: 'The issue is of certain types' },
  { value: 'actor_role', label: 'The actor has a role' },
  { value: 'query', label: 'Matches a CoreQL query' },
];

export const ACTION_CHOICES: readonly Choice<AutomationActionType>[] = [
  { value: 'add_comment', label: 'Add a comment' },
  { value: 'transition_issue', label: 'Change status' },
  { value: 'assign_issue', label: 'Assign the issue' },
  { value: 'set_field', label: 'Change a field' },
  { value: 'add_label', label: 'Add a label' },
  { value: 'remove_label', label: 'Remove a label' },
  { value: 'create_subtask', label: 'Create a subtask' },
  { value: 'send_webhook', label: 'Send a webhook' },
  { value: 'send_notification', label: 'Send a notice' },
];

/** Fields of an issue a condition can compare. */
export const COMPARABLE_FIELDS: readonly Choice[] = [
  { value: 'status', label: 'Status' },
  { value: 'status_category', label: 'Status category' },
  { value: 'priority', label: 'Priority' },
  { value: 'type', label: 'Type' },
  { value: 'summary', label: 'Summary' },
  { value: 'assignee', label: 'Assignee' },
  { value: 'reporter', label: 'Reporter' },
];

/** Fields an action can write. */
export const SETTABLE_FIELDS: readonly Choice[] = [
  { value: 'summary', label: 'Summary' },
  { value: 'description', label: 'Description' },
  { value: 'priority', label: 'Priority' },
  { value: 'story_points', label: 'Story points' },
  { value: 'due_date', label: 'Due date' },
];

/** Fields whose change can fire an update trigger. */
export const UPDATED_FIELDS: readonly Choice[] = [
  { value: '', label: 'Any field' },
  { value: 'summary', label: 'Summary' },
  { value: 'description', label: 'Description' },
  { value: 'priority', label: 'Priority' },
  { value: 'assignee', label: 'Assignee' },
  { value: 'labels', label: 'Labels' },
];

export const ROLE_CHOICES: readonly Choice[] = [
  { value: 'lead', label: 'Project lead' },
  { value: 'contributor', label: 'Contributor' },
  { value: 'viewer', label: 'Viewer' },
  { value: 'org_admin', label: 'Organization administrator' },
];

export const ASSIGN_CHOICES: readonly Choice[] = [
  { value: 'reporter', label: 'Whoever reported the issue' },
  { value: 'lead', label: 'Project lead' },
  { value: 'user', label: 'A specific person' },
  { value: 'round_robin', label: 'Round robin in a team' },
];

export const NOTIFY_CHOICES: readonly Choice[] = [
  { value: 'assignee', label: 'Assignee' },
  { value: 'reporter', label: 'Reporter' },
  { value: 'lead', label: 'Project lead' },
  { value: 'user', label: 'A specific person' },
];

/** Closed list of placeholders the server accepts inside texts. */
export const SMART_VALUES: readonly Choice[] = [
  { value: 'issue.key', label: 'Key' },
  { value: 'issue.summary', label: 'Summary' },
  { value: 'issue.status', label: 'Status' },
  { value: 'issue.priority', label: 'Priority' },
  { value: 'issue.type', label: 'Type' },
  { value: 'actor.name', label: 'The actor' },
  { value: 'project.key', label: 'Project key' },
  { value: 'project.name', label: 'Project' },
  { value: 'trigger.from', label: 'Previous status' },
  { value: 'trigger.to', label: 'New status' },
  { value: 'rule.name', label: 'Rule name' },
];

export const MAX_ACTIONS = 10;
export const MAX_CONDITIONS = 10;
export const MIN_EVERY_MINUTES = 5;
export const MAX_EVERY_MINUTES = 7 * 24 * 60;
export const MAX_NAME_LENGTH = 120;
export const MAX_TEXT_LENGTH = 2000;

const labelOf = (list: readonly Choice[], value: string | undefined): string =>
  list.find((c) => c.value === value)?.label ?? value ?? '';

export const triggerLabel = (type: AutomationTriggerType): string => labelOf(TRIGGER_CHOICES, type);
export const actionLabel = (type: AutomationActionType): string => labelOf(ACTION_CHOICES, type);
export const conditionLabel = (type: AutomationConditionType): string =>
  labelOf(CONDITION_CHOICES, type);

export function emptyRule(): AutomationRuleDraft {
  return {
    name: '',
    enabled: true,
    trigger: { type: 'issue_created' },
    conditions: [],
    actions: [{ type: 'add_comment', text: '' }],
  };
}

/** A trigger of the type with its defaults; parameters of other types are dropped. */
export function triggerOfType(type: AutomationTriggerType): AutomationTrigger {
  return type === 'scheduled' ? { type, everyMinutes: 60, query: '' } : { type };
}

export function conditionOfType(type: AutomationConditionType): AutomationCondition {
  switch (type) {
    case 'field_equals':
      return { type, field: 'priority', value: '' };
    case 'field_in':
      return { type, field: 'status', values: [] };
    case 'issue_type':
      return { type, values: [] };
    case 'actor_role':
      return { type, role: 'lead' };
    default:
      return { type: 'query', query: '' };
  }
}

export function actionOfType(type: AutomationActionType): AutomationAction {
  switch (type) {
    case 'transition_issue':
      return { type, status: '' };
    case 'assign_issue':
      return { type, who: 'reporter' };
    case 'set_field':
      return { type, field: 'priority', value: '' };
    case 'add_comment':
    case 'create_subtask':
      return { type, text: '' };
    case 'add_label':
    case 'remove_label':
      return { type, label: '' };
    case 'send_webhook':
      return { type, url: '' };
    default:
      return { type: 'send_notification', who: 'assignee', text: '' };
  }
}

// List operations. All of them return a new list.

export function addItem<T>(list: readonly T[], item: T, max: number): readonly T[] {
  return list.length >= max ? list : [...list, item];
}

export function removeAt<T>(list: readonly T[], index: number): readonly T[] {
  return list.filter((_, i) => i !== index);
}

export function replaceAt<T>(list: readonly T[], index: number, item: T): readonly T[] {
  return list.map((current, i) => (i === index ? item : current));
}

/** Moves the item one place (delta -1 up, +1 down); out of range leaves the list as it is. */
export function moveItem<T>(list: readonly T[], index: number, delta: -1 | 1): readonly T[] {
  const target = index + delta;
  if (index < 0 || index >= list.length || target < 0 || target >= list.length) return list;
  const next = [...list];
  [next[index], next[target]] = [next[target], next[index]];
  return next;
}

/** Duplicate of a rule for "Duplicate": same definition, new name, disabled. */
export function duplicateDraft(rule: AutomationRuleDraft): AutomationRuleDraft {
  return {
    name: `${rule.name} (copy)`.slice(0, MAX_NAME_LENGTH),
    enabled: false,
    trigger: { ...rule.trigger },
    conditions: rule.conditions.map((c) => ({
      ...c,
      values: c.values ? [...c.values] : undefined,
    })),
    actions: rule.actions.map((a) => ({ ...a })),
  };
}

/** Splits a comma or line separated list into trimmed non-empty values. */
export function parseList(text: string): readonly string[] {
  return text
    .split(/[,\n]/)
    .map((part) => part.trim())
    .filter((part) => part !== '');
}

// Summary sentence.

const q = (text: string | undefined): string => (text?.trim() ? `"${text.trim()}"` : '…');
const listOf = (values: readonly string[] | undefined): string =>
  values && values.length > 0 ? values.map((v) => `"${v}"`).join(' or ') : '…';

export function summarizeTrigger(t: AutomationTrigger): string {
  switch (t.type) {
    case 'issue_created':
      return 'when an issue is created';
    case 'issue_updated':
      return t.field
        ? `when the ${labelOf(UPDATED_FIELDS, t.field).toLowerCase()} of an issue changes`
        : 'when an issue is updated';
    case 'issue_transitioned':
      if (t.from && t.to) return `when an issue moves from ${q(t.from)} to ${q(t.to)}`;
      if (t.to) return `when an issue moves to ${q(t.to)}`;
      if (t.from) return `when an issue leaves ${q(t.from)}`;
      return 'when an issue changes status';
    case 'comment_added':
      return 'when a comment is added';
    case 'sprint_started':
      return 'when a sprint starts';
    case 'sprint_completed':
      return 'when a sprint ends';
    case 'scheduled':
      return `every ${t.everyMinutes ?? '…'} minutes, for the issues matching ${q(t.query)}`;
  }
}

export function summarizeCondition(c: AutomationCondition): string {
  switch (c.type) {
    case 'query':
      return `it matches ${q(c.query)}`;
    case 'field_equals':
      return `${labelOf(COMPARABLE_FIELDS, c.field).toLowerCase()} is ${q(c.value)}`;
    case 'field_in':
      return `${labelOf(COMPARABLE_FIELDS, c.field).toLowerCase()} is ${listOf(c.values)}`;
    case 'actor_role':
      return `the actor is ${labelOf(ROLE_CHOICES, c.role).toLowerCase()}`;
    case 'issue_type':
      return `the type is ${listOf(c.values)}`;
  }
}

function whoText(a: AutomationAction, names: (id: string) => string): string {
  switch (a.who) {
    case 'reporter':
      return 'its reporter';
    case 'assignee':
      return 'its assignee';
    case 'lead':
      return 'the project lead';
    case 'round_robin':
      return 'a team in turns';
    case 'user':
      return a.userId ? names(a.userId) : '…';
    default:
      return '…';
  }
}

export function summarizeAction(
  a: AutomationAction,
  names: (id: string) => string = (id) => id,
): string {
  switch (a.type) {
    case 'transition_issue':
      return `move the issue to ${q(a.status)}`;
    case 'assign_issue':
      return `assign it to ${whoText(a, names)}`;
    case 'set_field':
      return `change ${labelOf(SETTABLE_FIELDS, a.field).toLowerCase()} to ${q(a.value)}`;
    case 'add_comment':
      return `add the comment ${q(a.text)}`;
    case 'add_label':
      return `add the label ${q(a.label)}`;
    case 'remove_label':
      return `remove the label ${q(a.label)}`;
    case 'create_subtask':
      return `create the subtask ${q(a.text)}`;
    case 'send_webhook':
      return `send a webhook to ${q(a.url)}`;
    case 'send_notification':
      return `notify ${whoText(a, names)}: ${q(a.text)}`;
  }
}

function joinAnd(parts: readonly string[]): string {
  if (parts.length <= 1) return parts[0] ?? '';
  return `${parts.slice(0, -1).join(', ')} and ${parts[parts.length - 1]}`;
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** The rule as one sentence: "When ..., if ..., then ...". */
export function summarizeRule(
  rule: Pick<AutomationRuleDraft, 'trigger' | 'conditions' | 'actions'>,
  names?: (id: string) => string,
): string {
  const parts = [capitalize(summarizeTrigger(rule.trigger))];
  if (rule.conditions.length > 0) {
    parts.push(`if ${joinAnd(rule.conditions.map(summarizeCondition))}`);
  }
  const actions =
    rule.actions.length > 0 ? joinAnd(rule.actions.map((a) => summarizeAction(a, names))) : '…';
  parts.push(`then ${actions}`);
  return `${parts.join(', ')}.`;
}

// Local validation (the server validates again).

export interface RuleProblem {
  /** Where it is: "name", "trigger", "conditions[0]", "actions[1]". */
  readonly path: string;
  readonly message: string;
}

const SMART_KEYS = new Set(SMART_VALUES.map((s) => s.value));

/** Message when a text uses braces that are not a known smart value; null when it is fine. */
export function smartValueProblem(text: string | undefined): string | null {
  if (!text) return null;
  const stripped = text.replace(/\{\{\s*([^{}]*?)\s*\}\}/g, (_, key: string) =>
    SMART_KEYS.has(key) ? '' : '\u0000',
  );
  if (stripped.includes('\u0000')) return 'There is a smart value that does not exist.';
  if (stripped.includes('{{') || stripped.includes('}}'))
    return 'There are unclosed double braces.';
  return null;
}

function textProblem(text: string | undefined, required: boolean): string | null {
  if (required && !text?.trim()) return 'The text is required.';
  if ((text?.length ?? 0) > MAX_TEXT_LENGTH) return `Allows up to ${MAX_TEXT_LENGTH} characters.`;
  return smartValueProblem(text);
}

export function validateRule(rule: AutomationRuleDraft): readonly RuleProblem[] {
  const out: RuleProblem[] = [];
  const name = rule.name.trim();
  if (!name) out.push({ path: 'name', message: 'Write a name for the rule.' });
  else if (name.length > MAX_NAME_LENGTH)
    out.push({ path: 'name', message: `The name allows up to ${MAX_NAME_LENGTH} characters.` });

  const t = rule.trigger;
  if (t.type === 'scheduled') {
    const every = t.everyMinutes ?? 0;
    if (!Number.isInteger(every) || every < MIN_EVERY_MINUTES || every > MAX_EVERY_MINUTES)
      out.push({
        path: 'trigger',
        message: `The interval goes from ${MIN_EVERY_MINUTES} minutes to ${MAX_EVERY_MINUTES} (one week).`,
      });
    if (!t.query?.trim())
      out.push({ path: 'trigger', message: 'Indicate the query of the issues to check.' });
  }

  if (rule.conditions.length > MAX_CONDITIONS)
    out.push({ path: 'conditions', message: `At most ${MAX_CONDITIONS} conditions.` });
  rule.conditions.forEach((c, i) => {
    const path = `conditions[${i}]`;
    if (c.type === 'query' && !c.query?.trim())
      out.push({ path, message: 'Write the CoreQL query.' });
    if (c.type === 'field_equals' && !c.value?.trim())
      out.push({ path, message: 'Indicate the value to compare.' });
    if (c.type === 'field_in' && (c.values?.length ?? 0) === 0)
      out.push({ path, message: 'Indicate at least one value.' });
    if (c.type === 'issue_type' && (c.values?.length ?? 0) === 0)
      out.push({ path, message: 'Indicate at least one issue type.' });
  });

  if (rule.actions.length === 0) out.push({ path: 'actions', message: 'Add at least one action.' });
  if (rule.actions.length > MAX_ACTIONS)
    out.push({ path: 'actions', message: `At most ${MAX_ACTIONS} actions.` });
  rule.actions.forEach((a, i) => {
    const path = `actions[${i}]`;
    const fail = (message: string | null): void => {
      if (message) out.push({ path, message });
    };
    switch (a.type) {
      case 'transition_issue':
        if (!a.status?.trim()) fail('Indicate the target status.');
        break;
      case 'assign_issue':
        if (a.who === 'user' && !a.userId) fail('Choose the person.');
        if (a.who === 'round_robin' && !a.teamId) fail('Choose the team.');
        break;
      case 'set_field':
        fail(textProblem(a.value, false));
        break;
      case 'add_comment':
      case 'create_subtask':
        fail(textProblem(a.text, true));
        break;
      case 'add_label':
      case 'remove_label':
        if (!a.label?.trim()) fail('Write the label.');
        else if (a.label.length > 50) fail('The label allows up to 50 characters.');
        break;
      case 'send_webhook':
        if (!/^https?:\/\/\S+$/i.test(a.url ?? ''))
          fail('The address must start with http or https.');
        break;
      case 'send_notification':
        if (a.who === 'user' && !a.userId) fail('Choose the person.');
        else fail(textProblem(a.text, true));
        break;
    }
  });
  return out;
}

/** Problems of one path prefix, for showing them next to the item. */
export function problemsOf(problems: readonly RuleProblem[], path: string): readonly string[] {
  return problems.filter((p) => p.path === path).map((p) => p.message);
}
