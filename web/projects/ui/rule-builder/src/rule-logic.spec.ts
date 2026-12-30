import type { AutomationRuleDraft } from '@corelog/core';

import {
  actionOfType,
  addItem,
  duplicateDraft,
  emptyRule,
  moveItem,
  parseList,
  removeAt,
  smartValueProblem,
  summarizeRule,
  triggerOfType,
  validateRule,
} from './rule-logic';

const rule = (patch: Partial<AutomationRuleDraft> = {}): AutomationRuleDraft => ({
  ...emptyRule(),
  name: 'Rule',
  actions: [{ type: 'add_comment', text: 'Hello' }],
  ...patch,
});

describe('list operations', () => {
  it('moves an item up and down and ignores the edges', () => {
    expect(moveItem(['a', 'b', 'c'], 1, -1)).toEqual(['b', 'a', 'c']);
    expect(moveItem(['a', 'b', 'c'], 1, 1)).toEqual(['a', 'c', 'b']);
    const list = ['a', 'b'];
    expect(moveItem(list, 0, -1)).toBe(list);
    expect(moveItem(list, 1, 1)).toBe(list);
  });

  it('adds up to the maximum and removes by index', () => {
    expect(addItem([1, 2], 3, 3)).toEqual([1, 2, 3]);
    expect(addItem([1, 2, 3], 4, 3)).toEqual([1, 2, 3]);
    expect(removeAt([1, 2, 3], 1)).toEqual([1, 3]);
  });

  it('parses comma lists', () => {
    expect(parseList(' Bug, Task ,, ')).toEqual(['Bug', 'Task']);
  });
});

describe('summarizeRule', () => {
  it('reads the rule as a sentence', () => {
    const text = summarizeRule(
      rule({
        trigger: { type: 'issue_transitioned', to: 'Done' },
        conditions: [{ type: 'field_equals', field: 'priority', value: 'High' }],
        actions: [{ type: 'add_comment', text: 'Ready {{issue.key}}' }],
      }),
    );
    expect(text).toBe(
      'When an issue moves to "Done", if priority is "High", then add the comment "Ready {{issue.key}}".',
    );
  });

  it('joins several actions and omits an empty condition list', () => {
    const text = summarizeRule(
      rule({
        actions: [
          { type: 'add_label', label: 'urgent' },
          { type: 'assign_issue', who: 'lead' },
        ],
      }),
    );
    expect(text).toBe(
      'When an issue is created, then add the label "urgent" and assign it to the project lead.',
    );
  });

  it('shows placeholders for empty values and names people', () => {
    expect(summarizeRule(rule({ actions: [{ type: 'transition_issue', status: '' }] }))).toContain(
      '…',
    );
    const text = summarizeRule(
      rule({ actions: [{ type: 'assign_issue', who: 'user', userId: 'u1' }] }),
      (id) => (id === 'u1' ? 'Ana' : '?'),
    );
    expect(text).toContain('Ana');
  });

  it('describes a scheduled trigger', () => {
    expect(
      summarizeRule(rule({ trigger: { type: 'scheduled', everyMinutes: 60, query: 'a = b' } })),
    ).toMatch(/^Every 60 minutes, for the issues matching "a = b"/);
  });
});

describe('validateRule', () => {
  it('accepts a complete rule', () => {
    expect(validateRule(rule())).toEqual([]);
  });

  it('requires a name and at least one action', () => {
    const paths = validateRule(rule({ name: ' ', actions: [] })).map((p) => p.path);
    expect(paths).toEqual(['name', 'actions']);
  });

  it('checks the typed fields of each action', () => {
    const problems = validateRule(
      rule({
        actions: [
          { type: 'add_comment', text: '' },
          { type: 'assign_issue', who: 'user' },
          { type: 'send_webhook', url: 'ftp://x' },
          { type: 'add_label', label: '' },
        ],
      }),
    );
    expect(problems.map((p) => p.path)).toEqual([
      'actions[0]',
      'actions[1]',
      'actions[2]',
      'actions[3]',
    ]);
  });

  it('validates the interval and query of a scheduled rule', () => {
    const problems = validateRule(
      rule({ trigger: { ...triggerOfType('scheduled'), everyMinutes: 1, query: '' } }),
    );
    expect(problems.filter((p) => p.path === 'trigger')).toHaveLength(2);
  });

  it('rejects unknown smart values and unclosed braces', () => {
    expect(smartValueProblem('Hello {{issue.key}}')).toBeNull();
    expect(smartValueProblem('Hello {{issue.nope}}')).not.toBeNull();
    expect(smartValueProblem('Hello {{issue.key')).not.toBeNull();
    expect(validateRule(rule({ actions: [{ type: 'add_comment', text: '{{x}}' }] }))).toHaveLength(
      1,
    );
  });

  it('requires values in list conditions', () => {
    const problems = validateRule(
      rule({
        conditions: [
          { type: 'field_in', field: 'status', values: [] },
          { type: 'query', query: '' },
        ],
      }),
    );
    expect(problems.map((p) => p.path)).toEqual(['conditions[0]', 'conditions[1]']);
  });
});

describe('duplicateDraft', () => {
  it('copies the definition disabled with a new name', () => {
    const original = rule({ enabled: true, actions: [actionOfType('add_label')] });
    const copy = duplicateDraft(original);
    expect(copy.name).toBe('Rule (copy)');
    expect(copy.enabled).toBe(false);
    expect(copy.actions[0]).not.toBe(original.actions[0]);
  });
});
