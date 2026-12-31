import { Component, signal } from '@angular/core';
import { ComponentFixture, TestBed } from '@angular/core/testing';
import { KanbanActivity, KanbanApiService, NotificationService } from '@corelog/core';
import { Subject, of, throwError } from 'rxjs';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

import { CardHistory } from './card-history';

function entry(id: string, createdAt: string, actorName = 'Ana'): KanbanActivity {
  return {
    id,
    cardId: 'c1',
    actorName,
    action: 'card.updated',
    detail: '',
    createdAt,
  };
}

@Component({
  imports: [CardHistory],
  template: `<app-card-history [boardId]="boardId()" [cardId]="cardId()" [version]="version()" />`,
})
class Host {
  readonly boardId = signal('b1');
  readonly cardId = signal('c1');
  readonly version = signal(1);
}

describe('CardHistory', () => {
  let listActivity: ReturnType<typeof vi.fn>;
  let notifyError: ReturnType<typeof vi.fn>;
  let fixture: ComponentFixture<Host>;
  let el: HTMLElement;

  function toggleButton(): HTMLButtonElement {
    return el.querySelector<HTMLButtonElement>('.card-history__toggle')!;
  }

  beforeEach(() => {
    listActivity = vi.fn((..._args: unknown[]) =>
      of([entry('e1', '2026-12-01T10:00:00Z', 'Luis'), entry('e2', '2026-12-03T10:00:00Z', 'Ana')]),
    );
    notifyError = vi.fn();
    TestBed.configureTestingModule({
      imports: [Host],
      providers: [
        { provide: KanbanApiService, useValue: { listActivity } },
        { provide: NotificationService, useValue: { error: notifyError } },
      ],
    });
    fixture = TestBed.createComponent(Host);
    el = fixture.nativeElement as HTMLElement;
    fixture.detectChanges();
  });

  afterEach(() => {
    TestBed.resetTestingModule();
  });

  it('stays collapsed and does not call the API until the user asks for it', () => {
    expect(listActivity).not.toHaveBeenCalled();
    expect(el.querySelector('.card-history__list')).toBeNull();
    expect(toggleButton().getAttribute('aria-expanded')).toBe('false');
  });

  it('loads only the entries of the card and lists them newest first', () => {
    toggleButton().click();
    fixture.detectChanges();

    expect(listActivity).toHaveBeenCalledWith('b1', 'c1');
    const actors = Array.from(el.querySelectorAll('.card-history__actor')).map((node) =>
      node.textContent?.trim(),
    );
    expect(actors).toEqual(['Ana', 'Luis']);
    expect(toggleButton().textContent?.trim()).toBe('Ocultar historial');
  });

  it('reloads the history when the card version changes while it is open', () => {
    toggleButton().click();
    fixture.detectChanges();
    expect(listActivity).toHaveBeenCalledTimes(1);

    fixture.componentInstance.version.set(2);
    fixture.detectChanges();

    expect(listActivity).toHaveBeenCalledTimes(2);
  });

  it('shows the empty message when the card has no history', () => {
    listActivity.mockReturnValueOnce(of([]));
    toggleButton().click();
    fixture.detectChanges();

    expect(el.textContent).toContain('Esta tarjeta todavía no tiene historial.');
  });

  it('shows an alert and notifies the error when the history cannot be loaded', () => {
    const failure = new Error('boom');
    listActivity.mockReturnValueOnce(throwError(() => failure));
    toggleButton().click();
    fixture.detectChanges();

    expect(el.querySelector('[role="alert"]')?.textContent).toContain(
      'No se pudo cargar el historial.',
    );
    expect(notifyError).toHaveBeenCalledWith(failure);
  });

  it('drops an answer that arrives after the history was collapsed', () => {
    const pending = new Subject<KanbanActivity[]>();
    listActivity.mockReturnValueOnce(pending.asObservable());
    toggleButton().click();
    fixture.detectChanges();

    toggleButton().click(); // collapse: the open request is cancelled
    fixture.detectChanges();
    pending.next([entry('old', '2026-01-01T00:00:00Z', 'Antigua')]);
    pending.complete();
    fixture.detectChanges();

    expect(el.textContent).not.toContain('Antigua');
  });
});
