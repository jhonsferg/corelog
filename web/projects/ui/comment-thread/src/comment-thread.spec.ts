import { TestBed } from '@angular/core/testing';

import { CommentThread, CommentThreadView, CommentView } from './comment-thread';

const CHOICES = [
  { key: 'thumbs_up', glyph: 'A', label: 'Like' },
  { key: 'heart', glyph: 'B', label: 'Love it' },
];

function comment(overrides: Partial<CommentView> = {}): CommentView {
  return {
    id: 'c1',
    authorId: 'u1',
    authorName: 'Ana Torres',
    body: 'Hello team',
    timeText: '1 hour ago',
    timeTitle: 'November 27',
    edited: false,
    deleted: false,
    internal: false,
    reactions: [],
    canEdit: false,
    canDelete: false,
    ...overrides,
  };
}

function mount(thread: CommentThreadView): {
  el: HTMLElement;
  events: Record<string, unknown[]>;
} {
  const fixture = TestBed.createComponent(CommentThread);
  fixture.componentRef.setInput('thread', thread);
  fixture.componentRef.setInput('reactionChoices', CHOICES);
  const events: Record<string, unknown[]> = { react: [], edit: [], remove: [], reply: [] };
  const component = fixture.componentInstance;
  component.react.subscribe((value) => events['react'].push(value));
  component.edit.subscribe((value) => events['edit'].push(value));
  component.remove.subscribe((value) => events['remove'].push(value));
  component.reply.subscribe((value) => events['reply'].push(value));
  fixture.detectChanges();
  return { el: fixture.nativeElement as HTMLElement, events };
}

function button(el: HTMLElement, text: string): HTMLButtonElement | undefined {
  return Array.from(el.querySelectorAll('button')).find((item) =>
    item.textContent?.trim().startsWith(text),
  );
}

describe('CommentThread', () => {
  it('shows author, body, replies and the internal badge', () => {
    const { el } = mount({
      ...comment({ internal: true }),
      replies: [comment({ id: 'c2', authorName: 'Luis', body: 'Respuesta' })],
    });
    expect(el.textContent).toContain('Ana Torres');
    expect(el.textContent).toContain('Respuesta');
    expect(el.querySelector('[data-testid="comment-internal"]')).not.toBeNull();
    expect(el.querySelectorAll('[data-testid="comment"]')).toHaveLength(2);
  });

  it('replaces a deleted comment with a placeholder and offers no actions', () => {
    const { el } = mount({
      ...comment({ deleted: true, canEdit: true, canDelete: true }),
      replies: [],
    });
    expect(el.textContent).toContain('Comment deleted');
    expect(button(el, 'Edit')).toBeUndefined();
  });

  it('offers edit and delete only when the viewer may', () => {
    const { el } = mount({ ...comment(), replies: [] });
    expect(button(el, 'Edit')).toBeUndefined();
    expect(button(el, 'Delete')).toBeUndefined();
    const own = mount({ ...comment({ canEdit: true, canDelete: true }), replies: [] });
    button(own.el, 'Edit')?.click();
    button(own.el, 'Delete')?.click();
    expect(own.events['edit']).toEqual(['c1']);
    expect(own.events['remove']).toEqual(['c1']);
  });

  it('toggles a reaction and marks the ones the viewer already gave', () => {
    const { el, events } = mount({
      ...comment({
        reactions: [{ key: 'heart', glyph: 'B', label: 'Love it', count: 2, viewerReacted: true }],
      }),
      replies: [],
    });
    const mine = el.querySelector<HTMLButtonElement>('.comment-thread__reaction');
    expect(mine?.getAttribute('aria-pressed')).toBe('true');
    mine?.click();
    expect(events['react']).toEqual([{ commentId: 'c1', key: 'heart' }]);
  });

  it('opens the reaction picker and picks one', () => {
    const { el, events } = mount({ ...comment(), replies: [] });
    el.querySelector<HTMLButtonElement>('[aria-label="Add reaction"]')?.click();
    TestBed.tick();
    // The picker lives in the overlay container, so the whole document is the search root.
    const choice = document.querySelector<HTMLButtonElement>('[aria-label="Like"]');
    expect(choice).not.toBeNull();
    expect(el.querySelector('[aria-label="Like"]')).toBeNull();
    choice?.click();
    expect(events['react']).toEqual([{ commentId: 'c1', key: 'thumbs_up' }]);
    TestBed.tick();
    expect(document.querySelector('[aria-label="Like"]')).toBeNull();
  });

  it('closes the picker with Escape and returns the focus to its button', () => {
    const { el } = mount({ ...comment(), replies: [] });
    const trigger = el.querySelector<HTMLButtonElement>('[aria-label="Add reaction"]');
    trigger?.click();
    TestBed.tick();
    const group = document.querySelector('[aria-label="Reactions"]');
    group?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
    TestBed.tick();
    expect(document.querySelector('[aria-label="Reactions"]')).toBeNull();
    expect(document.activeElement).toBe(trigger);
  });

  it('asks to reply only on root comments', () => {
    const { el, events } = mount({
      ...comment(),
      replies: [comment({ id: 'c2' })],
    });
    const replyButtons = Array.from(el.querySelectorAll('button')).filter(
      (item) => item.textContent?.trim() === 'Responder',
    );
    expect(replyButtons).toHaveLength(1);
    replyButtons[0].click();
    expect(events['reply']).toEqual(['c1']);
  });
});
