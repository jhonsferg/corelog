import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { AuthStore, KanbanApiService, KanbanComment, NotificationService } from '@corelog/core';
import { of } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CardComments } from './card-comments';

const mine: KanbanComment = {
  id: 'm1',
  authorId: 'me',
  authorName: 'Ana',
  body: 'Mi nota',
  createdAt: '2026-12-31T10:00:00Z',
};
const theirs: KanbanComment = {
  id: 't1',
  authorId: 'other',
  authorName: 'Luis',
  body: 'Su nota',
  createdAt: '2026-12-31T11:00:00Z',
};

@Component({
  imports: [CardComments],
  template: `<app-card-comments
    [cardId]="'c1'"
    [comments]="comments()"
    [commentable]="commentable()"
    [owner]="owner()"
    (changed)="changed = changed + 1"
  />`,
})
class Host {
  readonly comments = signal<readonly KanbanComment[]>([mine, theirs]);
  readonly commentable = signal(true);
  readonly owner = signal(false);
  changed = 0;
}

describe('CardComments', () => {
  let createComment: ReturnType<typeof vi.fn>;
  let deleteComment: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<Host>;
  let el: HTMLElement;

  function button(label: string): HTMLButtonElement | undefined {
    return Array.from(el.querySelectorAll<HTMLButtonElement>('button')).find(
      (candidate) => candidate.textContent?.trim() === label,
    );
  }

  function buttonCount(label: string): number {
    return Array.from(el.querySelectorAll<HTMLButtonElement>('button')).filter(
      (candidate) => candidate.textContent?.trim() === label,
    ).length;
  }

  function render(setup: (host: Host) => void = () => undefined): void {
    fixture = TestBed.createComponent(Host);
    setup(fixture.componentInstance);
    el = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  }

  beforeEach(() => {
    createComment = vi.fn((..._args: unknown[]) => of(null));
    deleteComment = vi.fn((..._args: unknown[]) => of(null));
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        {
          provide: KanbanApiService,
          useValue: { createComment, deleteComment, updateComment: vi.fn(() => of(null)) },
        },
        { provide: AuthStore, useValue: { user: () => ({ id: 'me' }) } },
        { provide: NotificationService, useValue: { error: vi.fn() } },
      ],
    });
  });

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('lets a commenter write a comment and edit its own, but not delete the others', () => {
    render();

    expect(el.querySelector('textarea[aria-label="Comentario nuevo"]')).not.toBeNull();
    expect(buttonCount('Editar')).toBe(1);
    expect(buttonCount('Borrar')).toBe(1);
    expect(el.textContent).toContain('Su nota');
  });

  it('shows neither the comment box nor any action to a viewer', () => {
    render((host) => host.commentable.set(false));

    expect(el.querySelector('textarea[aria-label="Comentario nuevo"]')).toBeNull();
    expect(button('Comentar')).toBeUndefined();
    expect(buttonCount('Editar')).toBe(0);
    expect(buttonCount('Borrar')).toBe(0);
    expect(el.textContent).toContain('Su nota');
  });

  it('lets a board owner delete any comment', () => {
    render((host) => host.owner.set(true));

    expect(buttonCount('Borrar')).toBe(2);
    expect(buttonCount('Editar')).toBe(1);
  });

  it('sends the new comment of a commenter to the card', () => {
    render();
    const box = el.querySelector<HTMLTextAreaElement>('textarea[aria-label="Comentario nuevo"]')!;
    box.value = '  Listo  ';
    button('Comentar')!.click();
    fixture.detectChanges();

    expect(createComment).toHaveBeenCalledWith('c1', 'Listo');
    expect(fixture.componentInstance.changed).toBe(1);
  });
});
