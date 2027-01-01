import type {
  AutomationAction,
  AutomationActionType,
  AutomationCondition,
  AutomationConditionType,
  AutomationRuleDraft,
  AutomationTrigger,
  AutomationTriggerType,
} from '@corelog/core';

import { RULE_TEXTS_ES, type RuleTexts } from './rule-builder.messages';

export interface Choice<T extends string = string> {
  readonly value: T;
  readonly label: string;
}

type Labels = Readonly<Record<string, string>>;

/** The choices of a label table, in its order. */
export function choicesOf<T extends string = string>(labels: Labels): readonly Choice<T>[] {
  return Object.entries(labels).map(([value, label]) => ({ value: value as T, label }));
}

/** The label of a value in a table; the value itself when the table does not know it. */
function labelFrom(labels: Labels, value: string | undefined): string {
  if (value !== undefined && Object.prototype.hasOwnProperty.call(labels, value)) {
    return labels[value];
  }
  return value ?? '';
}

export const TRIGGER_CHOICES = choicesOf<AutomationTriggerType>(RULE_TEXTS_ES.triggerLabels);
export const CONDITION_CHOICES = choicesOf<AutomationConditionType>(
  RULE_TEXTS_ES.conditionLabels,
);
export const ACTION_CHOICES = choicesOf<AutomationActionType>(RULE_TEXTS_ES.actionLabels);

/** Fields of an issue a condition can compare. */
export const COMPARABLE_FIELDS = choicesOf(RULE_TEXTS_ES.comparableLabels);

/** Fields an action can write. */
export const SETTABLE_FIELDS = choicesOf(RULE_TEXTS_ES.settableLabels);

/** Fields whose change can fire an update trigger. */
export const UPDATED_FIELDS = choicesOf(RULE_TEXTS_ES.updatedLabels);

export const ROLE_CHOICES = choicesOf(RULE_TEXTS_ES.roleLabels);

export const ASSIGN_CHOICES = choicesOf(RULE_TEXTS_ES.assignLabels);

export const NOTIFY_CHOICES = choicesOf(RULE_TEXTS_ES.notifyLabels);

/** Closed list of placeholders the server accepts inside texts. */
export const SMART_VALUES = choicesOf(RULE_TEXTS_ES.smartLabels);

export const MAX_ACTIONS = 10;
export const MAX_CONDITIONS = 10;
export const MIN_EVERY_MINUTES = 5;
export const MAX_EVERY_MINUTES = 7 * 24 * 60;
export const MAX_NAME_LENGTH = 120;
export const MAX_TEXT_LENGTH = 2000;

export const triggerLabel = (
  type: AutomationTriggerType,
  texts: RuleTexts = RULE_TEXTS_ES,
): string => labelFrom(texts.triggerLabels, type);
export const actionLabel = (
  type: AutomationActionType,
  texts: RuleTexts = RULE_TEXTS_ES,
): string => labelFrom(texts.actionLabels, type);
export const conditionLabel = (
  type: AutomationConditionType,
  texts: RuleTexts = RULE_TEXTS_ES,
): string => labelFrom(texts.conditionLabels, type);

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

/** Duplicate of a rule for "Duplicar": same definition, new name, disabled. */
export function duplicateDraft(rule: AutomationRuleDraft): AutomationRuleDraft {
  return {
    name: `${rule.name} (copia)`.slice(0, MAX_NAME_LENGTH),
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

const q = (text: string | undefined): string => (text?.trim() ? `«${text.trim()}»` : '…');
const listOf = (values: readonly string[] | undefined, texts: RuleTexts): string =>
  values && values.length > 0
    ? values.map((v) => `«${v}»`).join(texts.sentences.listOr)
    : '…';

export function summarizeTrigger(t: AutomationTrigger, texts: RuleTexts = RULE_TEXTS_ES): string {
  const s = texts.sentences;
  switch (t.type) {
    case 'issue_created':
      return s.issueCreated;
    case 'issue_updated':
      return t.field
        ? s.updatedField(labelFrom(texts.updatedLabels, t.field).toLowerCase())
        : s.issueUpdated;
    case 'issue_transitioned':
      if (t.from && t.to) return s.transitionFromTo(q(t.from), q(t.to));
      if (t.to) return s.transitionTo(q(t.to));
      if (t.from) return s.transitionFrom(q(t.from));
      return s.transitionAny;
    case 'comment_added':
      return s.commentAdded;
    case 'sprint_started':
      return s.sprintStarted;
    case 'sprint_completed':
      return s.sprintCompleted;
    case 'scheduled':
      return s.scheduled(String(t.everyMinutes ?? '…'), q(t.query));
  }
}

export function summarizeCondition(
  c: AutomationCondition,
  texts: RuleTexts = RULE_TEXTS_ES,
): string {
  const s = texts.sentences;
  switch (c.type) {
    case 'query':
      return s.queryCondition(q(c.query));
    case 'field_equals':
      return s.fieldEquals(labelFrom(texts.comparableLabels, c.field).toLowerCase(), q(c.value));
    case 'field_in':
      return s.fieldIn(
        labelFrom(texts.comparableLabels, c.field).toLowerCase(),
        listOf(c.values, texts),
      );
    case 'actor_role':
      return s.actorRole(labelFrom(texts.roleLabels, c.role).toLowerCase());
    case 'issue_type':
      return s.issueType(listOf(c.values, texts));
  }
}

function whoText(
  a: AutomationAction,
  names: (id: string) => string,
  texts: RuleTexts,
): string {
  switch (a.who) {
    case 'reporter':
      return texts.sentences.whoReporter;
    case 'assignee':
      return texts.sentences.whoAssignee;
    case 'lead':
      return texts.sentences.whoLead;
    case 'round_robin':
      return texts.sentences.whoRoundRobin;
    case 'user':
      return a.userId ? names(a.userId) : '…';
    default:
      return '…';
  }
}

export function summarizeAction(
  a: AutomationAction,
  names: (id: string) => string = (id) => id,
  texts: RuleTexts = RULE_TEXTS_ES,
): string {
  const s = texts.sentences;
  switch (a.type) {
    case 'transition_issue':
      return s.transitionIssue(q(a.status));
    case 'assign_issue':
      return s.assignIssue(whoText(a, names, texts));
    case 'set_field':
      return s.setField(labelFrom(texts.settableLabels, a.field).toLowerCase(), q(a.value));
    case 'add_comment':
      return s.addComment(q(a.text));
    case 'add_label':
      return s.addLabel(q(a.label));
    case 'remove_label':
      return s.removeLabel(q(a.label));
    case 'create_subtask':
      return s.createSubtask(q(a.text));
    case 'send_webhook':
      return s.sendWebhook(q(a.url));
    case 'send_notification':
      return s.sendNotification(whoText(a, names, texts), q(a.text));
  }
}

function joinAnd(parts: readonly string[], texts: RuleTexts): string {
  if (parts.length <= 1) return parts[0] ?? '';
  return `${parts.slice(0, -1).join(', ')}${texts.sentences.listAnd}${parts[parts.length - 1]}`;
}

function capitalize(text: string): string {
  return text.charAt(0).toUpperCase() + text.slice(1);
}

/** The rule as one sentence: "Cuando ..., si ..., entonces ..." (or its English form). */
export function summarizeRule(
  rule: Pick<AutomationRuleDraft, 'trigger' | 'conditions' | 'actions'>,
  names?: (id: string) => string,
  texts: RuleTexts = RULE_TEXTS_ES,
): string {
  const parts = [capitalize(summarizeTrigger(rule.trigger, texts))];
  if (rule.conditions.length > 0) {
    const conditions = rule.conditions.map((c) => summarizeCondition(c, texts));
    parts.push(texts.sentences.ifClause(joinAnd(conditions, texts)));
  }
  const actions =
    rule.actions.length > 0
      ? joinAnd(
          rule.actions.map((a) => summarizeAction(a, names, texts)),
          texts,
        )
      : '…';
  parts.push(texts.sentences.thenClause(actions));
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
export function smartValueProblem(
  text: string | undefined,
  texts: RuleTexts = RULE_TEXTS_ES,
): string | null {
  if (!text) return null;
  const stripped = text.replace(/\{\{\s*([^{}]*?)\s*\}\}/g, (_, key: string) =>
    SMART_KEYS.has(key) ? '' : '\u0000',
  );
  if (stripped.includes('\u0000')) return texts.problems.unknownSmart;
  if (stripped.includes('{{') || stripped.includes('}}')) return texts.problems.unclosedBraces;
  return null;
}

function textProblem(
  text: string | undefined,
  required: boolean,
  texts: RuleTexts,
): string | null {
  if (required && !text?.trim()) return texts.problems.textRequired;
  if ((text?.length ?? 0) > MAX_TEXT_LENGTH) return texts.problems.textTooLong(MAX_TEXT_LENGTH);
  return smartValueProblem(text, texts);
}

export function validateRule(
  rule: AutomationRuleDraft,
  texts: RuleTexts = RULE_TEXTS_ES,
): readonly RuleProblem[] {
  const p = texts.problems;
  const out: RuleProblem[] = [];
  const name = rule.name.trim();
  if (!name) out.push({ path: 'name', message: p.nameRequired });
  else if (name.length > MAX_NAME_LENGTH)
    out.push({ path: 'name', message: p.nameTooLong(MAX_NAME_LENGTH) });

  const t = rule.trigger;
  if (t.type === 'scheduled') {
    const every = t.everyMinutes ?? 0;
    if (!Number.isInteger(every) || every < MIN_EVERY_MINUTES || every > MAX_EVERY_MINUTES)
      out.push({
        path: 'trigger',
        message: p.intervalRange(MIN_EVERY_MINUTES, MAX_EVERY_MINUTES),
      });
    if (!t.query?.trim()) out.push({ path: 'trigger', message: p.scheduledQueryRequired });
  }

  if (rule.conditions.length > MAX_CONDITIONS)
    out.push({ path: 'conditions', message: p.conditionsMax(MAX_CONDITIONS) });
  rule.conditions.forEach((c, i) => {
    const path = `conditions[${i}]`;
    if (c.type === 'query' && !c.query?.trim()) out.push({ path, message: p.coreqlRequired });
    if (c.type === 'field_equals' && !c.value?.trim())
      out.push({ path, message: p.valueRequired });
    if (c.type === 'field_in' && (c.values?.length ?? 0) === 0)
      out.push({ path, message: p.valuesRequired });
    if (c.type === 'issue_type' && (c.values?.length ?? 0) === 0)
      out.push({ path, message: p.typesRequired });
  });

  if (rule.actions.length === 0) out.push({ path: 'actions', message: p.actionRequired });
  if (rule.actions.length > MAX_ACTIONS)
    out.push({ path: 'actions', message: p.actionsMax(MAX_ACTIONS) });
  rule.actions.forEach((a, i) => {
    const path = `actions[${i}]`;
    const fail = (message: string | null): void => {
      if (message) out.push({ path, message });
    };
    switch (a.type) {
      case 'transition_issue':
        if (!a.status?.trim()) fail(p.targetStatusRequired);
        break;
      case 'assign_issue':
        if (a.who === 'user' && !a.userId) fail(p.personRequired);
        if (a.who === 'round_robin' && !a.teamId) fail(p.teamRequired);
        break;
      case 'set_field':
        fail(textProblem(a.value, false, texts));
        break;
      case 'add_comment':
      case 'create_subtask':
        fail(textProblem(a.text, true, texts));
        break;
      case 'add_label':
      case 'remove_label':
        if (!a.label?.trim()) fail(p.labelRequired);
        else if (a.label.length > 50) fail(p.labelTooLong(50));
        break;
      case 'send_webhook':
        if (!/^https?:\/\/\S+$/i.test(a.url ?? '')) fail(p.webhookUrl);
        break;
      case 'send_notification':
        if (a.who === 'user' && !a.userId) fail(p.personRequired);
        else fail(textProblem(a.text, true, texts));
        break;
    }
  });
  return out;
}

/** Problems of one path prefix, for showing them next to the item. */
export function problemsOf(problems: readonly RuleProblem[], path: string): readonly string[] {
  return problems.filter((p) => p.path === path).map((p) => p.message);
}
