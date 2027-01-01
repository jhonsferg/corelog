import type {
  ApiError,
  NotificationChannel,
  NotificationEvent,
  NotificationRecipient,
  NotificationRecipientType,
  NotificationRule,
  NotificationRuleInput,
} from '@corelog/core';

import { SCHEME_DRAFT_MESSAGES } from './scheme-draft.messages';

/** Texts of this module; the defaults are Spanish, the editor passes the texts of the current language. */
export type SchemeDraftTexts = typeof SCHEME_DRAFT_MESSAGES.es;

const SPANISH: SchemeDraftTexts = SCHEME_DRAFT_MESSAGES.es;

export interface EventGroup {
  readonly id: string;
  readonly title: string;
  readonly events: readonly EventInfo[];
}

export interface EventInfo {
  readonly event: NotificationEvent;
  readonly label: string;
  readonly hint: string;
}

/** The 13 events grouped for the matrix, in the order they are shown; their texts come from `eventGroups`. */
export const EVENT_GROUPS: readonly {
  readonly id: string;
  readonly events: readonly { readonly event: NotificationEvent }[];
}[] = [
  {
    id: 'issues',
    events: [
      { event: 'issue_created' },
      { event: 'issue_assigned' },
      { event: 'issue_updated' },
      { event: 'issue_transitioned' },
      { event: 'issue_resolved' },
    ],
  },
  {
    id: 'comments',
    events: [
      { event: 'issue_commented' },
      { event: 'issue_mentioned' },
      { event: 'comment_edited' },
    ],
  },
  { id: 'time', events: [{ event: 'worklog_logged' }] },
  {
    id: 'releases',
    events: [
      { event: 'version_released' },
      { event: 'sprint_started' },
      { event: 'sprint_completed' },
    ],
  },
  { id: 'filters', events: [{ event: 'filter_subscription' }] },
];

/** One row of the matrix while it is being edited. */
export interface DraftRule {
  readonly event: NotificationEvent;
  readonly recipients: readonly NotificationRecipient[];
  readonly channels: readonly NotificationChannel[];
  readonly overridden: boolean;
}

export function toDraft(rules: readonly NotificationRule[]): readonly DraftRule[] {
  return rules.map((rule) => ({ ...rule }));
}

function update(
  draft: readonly DraftRule[],
  event: NotificationEvent,
  change: (rule: DraftRule) => DraftRule,
): readonly DraftRule[] {
  return draft.map((rule) => (rule.event === event ? change(rule) : rule));
}

/** Makes a row own by this scope, keeping the values it inherited as the starting point. */
export function customize(
  draft: readonly DraftRule[],
  event: NotificationEvent,
): readonly DraftRule[] {
  return update(draft, event, (rule) => ({ ...rule, overridden: true }));
}

/** Turns a channel on or off. Editing a row customizes it. */
export function setChannel(
  draft: readonly DraftRule[],
  event: NotificationEvent,
  channel: NotificationChannel,
  enabled: boolean,
): readonly DraftRule[] {
  return update(draft, event, (rule) => {
    const without = rule.channels.filter((c) => c !== channel);
    return { ...rule, overridden: true, channels: enabled ? [...without, channel] : without };
  });
}

export function recipientKey(recipient: NotificationRecipient): string {
  return `${recipient.type}|${recipient.id ?? ''}|${recipient.role ?? ''}`;
}

/** Adds a recipient unless the row has it already. Editing a row customizes it. */
export function addRecipient(
  draft: readonly DraftRule[],
  event: NotificationEvent,
  recipient: NotificationRecipient,
): readonly DraftRule[] {
  return update(draft, event, (rule) => {
    const exists = rule.recipients.some((r) => recipientKey(r) === recipientKey(recipient));
    return {
      ...rule,
      overridden: true,
      recipients: exists ? rule.recipients : [...rule.recipients, recipient],
    };
  });
}

export function removeRecipient(
  draft: readonly DraftRule[],
  event: NotificationEvent,
  recipient: NotificationRecipient,
): readonly DraftRule[] {
  return update(draft, event, (rule) => ({
    ...rule,
    overridden: true,
    recipients: rule.recipients.filter((r) => recipientKey(r) !== recipientKey(recipient)),
  }));
}

function sameRule(a: DraftRule, b: NotificationRule): boolean {
  if (a.overridden !== b.overridden) return false;
  if (!a.overridden) return true;
  const channels = (rule: { channels: readonly NotificationChannel[] }): string =>
    [...rule.channels].sort().join(',');
  const recipients = (rule: { recipients: readonly NotificationRecipient[] }): string =>
    rule.recipients.map(recipientKey).sort().join(',');
  return channels(a) === channels(b) && recipients(a) === recipients(b);
}

/** True when the draft differs from what the server holds. */
export function isDirty(draft: readonly DraftRule[], saved: readonly NotificationRule[]): boolean {
  const byEvent = new Map(saved.map((rule) => [rule.event, rule] as const));
  return draft.some((rule) => {
    const original = byEvent.get(rule.event);
    return !original || !sameRule(rule, original);
  });
}

/** Rules to send: only the ones this scope owns, so the rest keep inheriting. */
export function toInputs(draft: readonly DraftRule[]): readonly NotificationRuleInput[] {
  return draft
    .filter((rule) => rule.overridden)
    .map(({ event, recipients, channels }) => ({ event, recipients, channels }));
}

/** How many rows the scope owns. */
export function overrideCount(draft: readonly DraftRule[]): number {
  return draft.filter((rule) => rule.overridden).length;
}

/**
 * Maps the details of a validation error to the rows that were sent. Details look like `rules[2].recipients`
 * (the index counts the rules of the request); anything else stays a general message.
 */
export function rowErrors(
  failure: ApiError,
  sent: readonly NotificationRuleInput[],
): { readonly byEvent: ReadonlyMap<NotificationEvent, string>; readonly general: string | null } {
  const byEvent = new Map<NotificationEvent, string>();
  for (const detail of failure.details) {
    const match = /rules\D*(\d+)/.exec(detail.field);
    const rule = match ? sent[Number(match[1])] : undefined;
    if (rule && !byEvent.has(rule.event)) byEvent.set(rule.event, detail.message);
  }
  return { byEvent, general: byEvent.size > 0 ? null : failure.message };
}

/** The event groups of the matrix with their texts. */
export function eventGroups(texts: SchemeDraftTexts = SPANISH): readonly EventGroup[] {
  const titles: Readonly<Record<string, string>> = texts.groups;
  const events: Readonly<Record<string, { label: string; hint: string }>> = texts.events;
  return EVENT_GROUPS.map((group) => ({
    id: group.id,
    title: titles[group.id] ?? group.id,
    events: group.events.map((info) => ({
      event: info.event,
      label: events[info.event]?.label ?? info.event,
      hint: events[info.event]?.hint ?? '',
    })),
  }));
}

/** Names of the channels in the given texts. */
export function channelLabels(
  texts: SchemeDraftTexts = SPANISH,
): Readonly<Record<NotificationChannel, string>> {
  return texts.channels;
}

/** Recipients that need no extra data, in the order the add menu lists them. */
export function simpleRecipients(
  texts: SchemeDraftTexts = SPANISH,
): readonly { type: NotificationRecipientType; label: string }[] {
  const labels: Readonly<Record<string, string>> = texts.recipients;
  return SIMPLE_RECIPIENT_TYPES.map((type) => ({ type, label: labels[type] ?? type }));
}

/** Names of the roles in the given texts. */
export function roleLabels(texts: SchemeDraftTexts = SPANISH): Readonly<Record<string, string>> {
  return texts.roles;
}

/** Label of a recipient chip; people and teams are looked up by id. */
export function recipientLabel(
  recipient: NotificationRecipient,
  names: { person(id: string): string; team(id: string): string },
  texts: SchemeDraftTexts = SPANISH,
): string {
  switch (recipient.type) {
    case 'user':
      return names.person(recipient.id ?? '');
    case 'team':
      return texts.team(names.team(recipient.id ?? ''));
    case 'role':
      return roleLabels(texts)[recipient.role ?? ''] ?? texts.role(recipient.role ?? '');
    default:
      return (
        simpleRecipients(texts).find((s) => s.type === recipient.type)?.label ?? recipient.type
      );
  }
}

const SIMPLE_RECIPIENT_TYPES: readonly NotificationRecipientType[] = [
  'reporter',
  'assignee',
  'watchers',
  'project_lead',
  'component_lead',
  'mentioned',
  'reply_target',
];
