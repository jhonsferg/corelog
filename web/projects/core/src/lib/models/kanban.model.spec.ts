import { describe, expect, it } from 'vitest';

import { canComment, canEdit, type KanbanRole } from './kanban.model';

describe('kanban roles', () => {
  it('lets commenters comment but not edit the board', () => {
    expect(canComment('commenter')).toBe(true);
    expect(canEdit('commenter')).toBe(false);
  });

  it('lets viewers neither comment nor edit', () => {
    expect(canComment('viewer')).toBe(false);
    expect(canEdit('viewer')).toBe(false);
  });

  it('lets editors and owners edit and comment', () => {
    for (const role of ['editor', 'owner'] satisfies KanbanRole[]) {
      expect(canEdit(role)).toBe(true);
      expect(canComment(role)).toBe(true);
    }
  });
});
